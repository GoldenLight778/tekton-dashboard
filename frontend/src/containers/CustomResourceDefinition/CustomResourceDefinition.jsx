/*
Copyright 2019-2026 The Tekton Authors
Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at
    http://www.apache.org/licenses/LICENSE-2.0
Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/
/* istanbul ignore file */

import { useMemo } from 'react';
import { useLocation, useMatches, useNavigate, useParams } from 'react-router';
import {
  getStatus,
  labels as labelConstants,
  urls,
  useTitleSync
} from '@tektoncd/dashboard-utils';
import {
  FormattedDate,
  Link,
  ResourceDetails,
  StatusIcon,
  Table
} from '@tektoncd/dashboard-components';

import { getViewChangeHandler } from '../../utils';
import { usePipelineRuns, useTaskRuns } from '../../api';
import { useResource } from '../../api/utils';

function RunHistoryPanel({ kind, loading, name, namespace, runs }) {
  const navigate = useNavigate();
  const isTask = kind === 'tasks';

  const filteredRuns = useMemo(() => {
    return (runs || [])
      .filter(run => {
        if (isTask) {
          return (
            run.spec?.taskRef?.name === name ||
            run.metadata?.labels?.[labelConstants.TASK] === name
          );
        }
        return (
          run.spec?.pipelineRef?.name === name ||
          run.metadata?.labels?.[labelConstants.PIPELINE] === name
        );
      })
      .sort(
        (a, b) =>
          new Date(b.metadata?.creationTimestamp || 0) -
          new Date(a.metadata?.creationTimestamp || 0)
      );
  }, [runs, isTask, name]);

  const headers = [
    { key: 'name', header: '执行名称' },
    { key: 'status', header: '状态' },
    { key: 'namespace', header: '命名空间' },
    { key: 'createdTime', header: '创建时间' }
  ];

  const rows = filteredRuns.map(run => {
    const runName = run.metadata?.name || '';
    const runNS = run.metadata?.namespace || namespace || 'default';
    const { reason, status } = getStatus(run);
    const detailURL = isTask
      ? urls.taskRuns.byName({ name: runName, namespace: runNS })
      : urls.pipelineRuns.byName({ name: runName, namespace: runNS });

    return {
      id: run.metadata?.uid || `${runNS}/${runName}`,
      name: (
        <Link
          onClick={e => {
            e.preventDefault();
            navigate(detailURL);
          }}
          to={detailURL}
        >
          {runName}
        </Link>
      ),
      status: (
        <div
          className="tkn--definition-status"
          style={{ display: 'inline-flex', alignItems: 'center', gap: '6px' }}
        >
          <StatusIcon reason={reason} status={status} />
          <span>{reason || status || 'Unknown'}</span>
        </div>
      ),
      namespace: runNS,
      createdTime: (
        <FormattedDate date={run.metadata?.creationTimestamp} relative />
      )
    };
  });

  return (
    <div style={{ marginTop: '12px' }}>
      <Table
        emptyTextAllNamespaces={
          isTask ? '暂无该任务的历史执行记录' : '暂无该流水线的历史执行记录'
        }
        emptyTextSelectedNamespace={
          isTask ? '暂无该任务的历史执行记录' : '暂无该流水线的历史执行记录'
        }
        headers={headers}
        loading={loading}
        rows={rows}
        selectedNamespace={namespace}
      />
    </div>
  );
}

function CustomResourceDefinition() {
  const location = useLocation();
  const navigate = useNavigate();

  const matches = useMatches();
  const params = useParams();

  const { name, namespace } = params;
  const match = matches.at(-1);
  let { group, kind, version } = match.handle || {};

  if (!(group && kind && version)) {
    // we're on a kubernetes resource extension page
    // grab values directly from the URL
    ({ group, kind, version } = params);
  }

  const queryParams = new URLSearchParams(location.search);
  const view = queryParams.get('view');

  const { data, error, isLoading: isFetching } = useResource({
    group,
    kind,
    params: {
      name,
      namespace
    },
    version
  });

  const isTask = kind === 'tasks';
  const isPipeline = kind === 'pipelines';

  const { data: taskRuns = [], isPending: isLoadingTaskRuns } = useTaskRuns(
    { namespace },
    { enabled: isTask }
  );
  const { data: pipelineRuns = [], isPending: isLoadingPipelineRuns } =
    usePipelineRuns({ namespace }, { enabled: isPipeline });

  const additionalTabs = [];
  if (isTask) {
    additionalTabs.push({
      id: 'history',
      label: '历史任务',
      content: (
        <RunHistoryPanel
          kind="tasks"
          loading={isLoadingTaskRuns}
          name={name}
          namespace={namespace}
          runs={taskRuns}
        />
      )
    });
  } else if (isPipeline) {
    additionalTabs.push({
      id: 'history',
      label: '历史流水线',
      content: (
        <RunHistoryPanel
          kind="pipelines"
          loading={isLoadingPipelineRuns}
          name={name}
          namespace={namespace}
          runs={pipelineRuns}
        />
      )
    });
  }

  useTitleSync({
    page: kind,
    resourceName: name
  });

  return (
    <ResourceDetails
      additionalTabs={additionalTabs}
      error={error}
      loading={isFetching}
      onViewChange={getViewChangeHandler({ location, navigate })}
      resource={data}
      view={view}
    />
  );
}

export default CustomResourceDefinition;
