package server

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	rbacv1 "k8s.io/api/rbac/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"

	"devops-platform/internal/k8s"
)

func TestRBACUnbindAndRebindDropsPreviousRolePermissions(t *testing.T) {
	srv := setupTestServer(t)
	defer srv.db.Close()

	var mu sync.Mutex
	roleBindings := make(map[string]rbacv1.RoleBinding)
	clusterRoleBindings := make(map[string]rbacv1.ClusterRoleBinding)

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		mu.Lock()
		defer mu.Unlock()

		path := r.URL.Path
		switch {
		case path == "/apis/rbac.authorization.k8s.io/v1/clusterrolebindings" && r.Method == http.MethodGet:
			sel := r.URL.Query().Get("labelSelector")
			list := rbacv1.ClusterRoleBindingList{TypeMeta: metav1.TypeMeta{APIVersion: "rbac.authorization.k8s.io/v1", Kind: "ClusterRoleBindingList"}}
			for _, item := range clusterRoleBindings {
				if strings.Contains(sel, "rbac.tekton-devops.io/role-name=") && !strings.Contains(sel, "rbac.tekton-devops.io/role-name="+item.Labels["rbac.tekton-devops.io/role-name"]) {
					continue
				}
				list.Items = append(list.Items, item)
			}
			_ = json.NewEncoder(w).Encode(list)
		case path == "/apis/rbac.authorization.k8s.io/v1/clusterrolebindings" && r.Method == http.MethodPost:
			var crb rbacv1.ClusterRoleBinding
			_ = json.NewDecoder(r.Body).Decode(&crb)
			clusterRoleBindings[crb.Name] = crb
			_ = json.NewEncoder(w).Encode(crb)
		case strings.HasPrefix(path, "/apis/rbac.authorization.k8s.io/v1/clusterrolebindings/") && r.Method == http.MethodDelete:
			name := strings.TrimPrefix(path, "/apis/rbac.authorization.k8s.io/v1/clusterrolebindings/")
			delete(clusterRoleBindings, name)
			_ = json.NewEncoder(w).Encode(metav1.Status{Status: "Success"})
		case path == "/apis/rbac.authorization.k8s.io/v1/rolebindings" && r.Method == http.MethodGet:
			sel := r.URL.Query().Get("labelSelector")
			list := rbacv1.RoleBindingList{TypeMeta: metav1.TypeMeta{APIVersion: "rbac.authorization.k8s.io/v1", Kind: "RoleBindingList"}}
			for _, item := range roleBindings {
				if strings.Contains(sel, "rbac.tekton-devops.io/role-name=") && !strings.Contains(sel, "rbac.tekton-devops.io/role-name="+item.Labels["rbac.tekton-devops.io/role-name"]) {
					continue
				}
				list.Items = append(list.Items, item)
			}
			_ = json.NewEncoder(w).Encode(list)
		case strings.HasPrefix(path, "/apis/rbac.authorization.k8s.io/v1/namespaces/") && strings.Contains(path, "/rolebindings"):
			parts := strings.Split(strings.Trim(path, "/"), "/")
			ns := parts[4]
			switch r.Method {
			case http.MethodPost:
				var rb rbacv1.RoleBinding
				if decErr := json.NewDecoder(r.Body).Decode(&rb); decErr != nil {
					t.Errorf("failed to decode RoleBinding POST: %v", decErr)
				}
				rb.Namespace = ns
				roleBindings[ns+"/"+rb.Name] = rb
				_ = json.NewEncoder(w).Encode(rb)
			case http.MethodPut:
				var rb rbacv1.RoleBinding
				if decErr := json.NewDecoder(r.Body).Decode(&rb); decErr != nil {
					t.Errorf("failed to decode RoleBinding PUT: %v", decErr)
				}
				rb.Namespace = ns
				if rb.Name == "" && len(parts) > 6 {
					rb.Name = parts[6]
				}
				roleBindings[ns+"/"+rb.Name] = rb
				_ = json.NewEncoder(w).Encode(rb)
			case http.MethodDelete:
				name := parts[6]
				delete(roleBindings, ns+"/"+name)
				_ = json.NewEncoder(w).Encode(metav1.Status{Status: "Success"})
			}
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer ts.Close()

	cs, err := kubernetes.NewForConfig(&rest.Config{
		Host: ts.URL,
		ContentConfig: rest.ContentConfig{
			ContentType: "application/json",
		},
	})
	if err != nil {
		t.Fatalf("failed to create clientset: %v", err)
	}
	if srv.k8sBundle == nil {
		srv.k8sBundle = &k8s.ClientBundle{}
	}
	srv.k8sBundle.Clientset = cs

	ctx := context.Background()

	// Seed two roles with different namespaces:
	// role-a (worker) -> ns-a
	// role-b (worker) -> ns-b
	srv.reconcileRoleNamespaceBindings(ctx, "role-a", "worker", []string{"ns-a"})
	srv.reconcileRoleNamespaceBindings(ctx, "role-b", "worker", []string{"ns-b"})

	// Bind test user to role-a in ns-a
	srv.syncUserRoleBindingsInternal(ctx, "testuser", "worker", "role-a", []string{"ns-a"})

	effRoleA, roleNameA, _, boundNSA := srv.resolveUserNamespaceRole(ctx, "testuser", "worker", "ns-a")
	if effRoleA != "worker" || roleNameA != "role-a" {
		t.Fatalf("expected testuser to have worker/role-a in ns-a, got %s/%s (bound=%v)", effRoleA, roleNameA, boundNSA)
	}
	effRoleBBefore, _, _, _ := srv.resolveUserNamespaceRole(ctx, "testuser", "worker", "ns-b")
	if effRoleBBefore != "none" {
		t.Fatalf("expected testuser to have 'none' in ns-b before rebind, got %s", effRoleBBefore)
	}

	// Now unbind testuser from role-a and bind to role-b (in ns-b)
	srv.syncUserRoleBindingsInternal(ctx, "testuser", "readonly", "role-b", []string{"ns-b"})

	// Verify testuser no longer has permissions in ns-a (even if globalRole is stale "worker")
	effRoleAAfter, _, _, boundNSAfter := srv.resolveUserNamespaceRole(ctx, "testuser", "worker", "ns-a")
	if effRoleAAfter != "none" {
		t.Fatalf("expected testuser to have 'none' in ns-a after rebind, got %s (bound=%v)", effRoleAAfter, boundNSAfter)
	}

	// Verify testuser now has permissions ONLY in ns-b via role-b, and groups do NOT include shared role-type group or role-a
	effRoleBAfter, roleNameBAfter, groupsAfter, _ := srv.resolveUserNamespaceRole(ctx, "testuser", "worker", "ns-b")
	if effRoleBAfter != "worker" || roleNameBAfter != "role-b" {
		t.Fatalf("expected testuser to have worker/role-b in ns-b after rebind, got %s/%s", effRoleBAfter, roleNameBAfter)
	}
	for _, g := range groupsAfter {
		if g == "tekton-devops:worker" || g == "tekton-devops:readonly" || g == "tekton-devops:role-a" {
			t.Fatalf("expected groupsAfter not to contain shared or previous role group, got %v", groupsAfter)
		}
	}

	// Verify wildcard "*" query (used by handleListRBACUsers) resolves the bound role-b and ["ns-b"]
	effWildcard, roleWildcard, _, boundWildcard := srv.resolveUserNamespaceRole(ctx, "testuser", "worker", "*")
	if effWildcard != "worker" || roleWildcard != "role-b" || len(boundWildcard) != 1 || boundWildcard[0] != "ns-b" {
		t.Fatalf("expected wildcard lookup to return worker/role-b/[ns-b], got %s/%s/%v", effWildcard, roleWildcard, boundWildcard)
	}

	// Verify role-a's RoleBinding in ns-a still exists (not deleted), has no testuser, and has no shared tekton-devops:worker group
	mu.Lock()
	var keys []string
	for k := range roleBindings {
		keys = append(keys, k)
	}
	rbA, ok := roleBindings["ns-a/tekton-devops-role-role-a-binding"]
	mu.Unlock()
	if !ok {
		t.Fatalf("expected role-a RoleBinding in ns-a to still exist, keys=%v", keys)
	}
	for _, subj := range rbA.Subjects {
		if subj.Kind == "User" && subj.Name == "testuser" {
			t.Fatalf("expected testuser to be removed from role-a RoleBinding Subjects, but still present")
		}
		if subj.Kind == "Group" && (subj.Name == "tekton-devops:worker" || subj.Name == "tekton-devops:readonly") {
			t.Fatalf("expected role-a RoleBinding not to contain shared role-type group %s", subj.Name)
		}
	}
}
