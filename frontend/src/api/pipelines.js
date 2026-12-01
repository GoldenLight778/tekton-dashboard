/*
Copyright 2019-2024 The Tekton Authors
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

import { deleteRequest, post, put } from './comms';
import {
  getKubeAPI,
  getTektonPipelinesAPIVersion,
  tektonAPIGroup,
  useCollection,
  useResource
} from './utils';

export function createTektonPipeline({
  name,
  namespace = 'default',
  description = '',
  taskName = 'build-step',
  taskRefName = '',
  stepImage = 'alpine:latest',
  stepScript = '#!/bin/sh\necho "Running Tekton Pipeline..."',
  rawResource
}) {
  const taskEntry = taskRefName
    ? {
        name: taskName || taskRefName,
        taskRef: {
          name: taskRefName
        }
      }
    : {
        name: taskName || 'execute',
        taskSpec: {
          steps: [
            {
              name: 'execute',
              image: stepImage || 'alpine:latest',
              script: stepScript || 'echo "Pipeline task executed"'
            }
          ]
        }
      };

  const resource = rawResource || {
    apiVersion: `tekton.dev/${getTektonPipelinesAPIVersion()}`,
    kind: 'Pipeline',
    metadata: {
      name,
      namespace: namespace || 'default'
    },
    spec: {
      ...(description ? { description } : {}),
      tasks: [taskEntry]
    }
  };

  const targetNamespace =
    resource?.metadata?.namespace || namespace || 'default';
  const uri = getKubeAPI({
    group: tektonAPIGroup,
    kind: 'pipelines',
    params: { namespace: targetNamespace },
    version: getTektonPipelinesAPIVersion()
  });
  return post(uri, resource).then(({ body }) => body);
}

export function updateTektonPipeline({
  name,
  namespace = 'default',
  rawResource
}) {
  const targetName = rawResource?.metadata?.name || name;
  const targetNamespace =
    rawResource?.metadata?.namespace || namespace || 'default';
  const uri = getKubeAPI({
    group: tektonAPIGroup,
    kind: 'pipelines',
    params: { name: targetName, namespace: targetNamespace },
    version: getTektonPipelinesAPIVersion()
  });
  return put(uri, rawResource).then(({ body }) => body);
}

export function deletePipeline({ name, namespace }) {
  const uri = getKubeAPI({
    group: tektonAPIGroup,
    kind: 'pipelines',
    params: { name, namespace },
    version: getTektonPipelinesAPIVersion()
  });
  return deleteRequest(uri);
}

export function usePipelines(params, queryConfig) {
  return useCollection({
    group: tektonAPIGroup,
    kind: 'pipelines',
    params,
    queryConfig,
    version: getTektonPipelinesAPIVersion()
  });
}

export function usePipeline(params, queryConfig) {
  return useResource({
    group: tektonAPIGroup,
    kind: 'pipelines',
    params,
    queryConfig,
    version: getTektonPipelinesAPIVersion()
  });
}
