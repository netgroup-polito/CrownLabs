import { useCallback, useContext } from 'react';
import { useApolloClient } from '@apollo/client';
import {
  Role,
  WorkspaceDocument,
  useApplyTenantMutation,
  useCopyTemplateMutation,
  useCreateWorkspaceMutation,
  type CreateWorkspaceMutationVariables,
  type WorkspaceQuery,
  type WorkspaceQueryVariables,
} from '../../../generated-types';
import { getTenantPatchJson } from '../../../graphql-components/utils';
import { AuthContext } from '../../../contexts/AuthContext';
import { makeRandomDigits } from '../../../utils';
import {
  buildTemplateCopy,
  errorMessage,
  type SourceTemplate,
} from './duplicateWorkspaceUtils';

const NAMESPACE_POLL_INTERVAL_MS = 1000;
const NAMESPACE_TIMEOUT_MS = 60 * 1000;

export interface DuplicateWorkspaceRequest {
  workspace: CreateWorkspaceMutationVariables;
  templates: SourceTemplate[];
  managerIds: string[];
}

export interface DuplicateWorkspaceOutcome {
  name: string;
  prettyName: string;
  copiedTemplates: number;
  addedManagers: number;
  failures: { kind: 'Template' | 'Manager'; name: string; reason: string }[];
}

const sleep = (ms: number) => new Promise(resolve => setTimeout(resolve, ms));

/**
 * Returns a function creating a new workspace, enrolling the given managers
 * and copying the given templates into it.
 *
 * The function throws if the workspace cannot be created; afterwards, the
 * failures concerning single managers or templates do not stop the process,
 * and they are reported in the returned outcome.
 */
export const useDuplicateWorkspace = () => {
  const { userId } = useContext(AuthContext);
  const client = useApolloClient();
  // No onError handlers: failures are collected and reported to the caller
  const [createWorkspace] = useCreateWorkspaceMutation();
  const [applyTenant] = useApplyTenantMutation();
  const [copyTemplate] = useCopyTemplateMutation();

  /** Waits for the operator to create the namespace of the workspace. */
  const waitForNamespace = useCallback(
    async (workspaceName: string): Promise<string> => {
      const deadline = Date.now() + NAMESPACE_TIMEOUT_MS;
      let lastError: unknown = null;
      while (Date.now() < deadline) {
        try {
          const { data } = await client.query<
            WorkspaceQuery,
            WorkspaceQueryVariables
          >({
            query: WorkspaceDocument,
            variables: { name: workspaceName },
            fetchPolicy: 'network-only',
          });
          const namespace = data.workspace?.status?.namespace;
          if (namespace?.created && namespace.name) return namespace.name;
        } catch (error) {
          lastError = error;
        }
        await sleep(NAMESPACE_POLL_INTERVAL_MS);
      }
      throw new Error(
        `the namespace of the workspace was not ready after ${NAMESPACE_TIMEOUT_MS / 1000}s` +
          (lastError ? ` (${errorMessage(lastError)})` : ''),
      );
    },
    [client],
  );

  return useCallback(
    async (
      request: DuplicateWorkspaceRequest,
      onProgress: (status: string) => void,
    ): Promise<DuplicateWorkspaceOutcome> => {
      const { workspace, templates, managerIds } = request;
      const { name } = workspace;
      const outcome: DuplicateWorkspaceOutcome = {
        name,
        prettyName: workspace.prettyName,
        copiedTemplates: 0,
        addedManagers: 0,
        failures: [],
      };

      onProgress('Creating workspace...');
      await createWorkspace({ variables: workspace });

      // Each tenant entry of the new workspace is owned by a dedicated field
      // manager, so that the server-side apply does not touch the others
      const fieldManager = `${name}-${userId || makeRandomDigits(10)}`;
      for (const [i, tenantId] of managerIds.entries()) {
        onProgress(`Adding managers (${i + 1}/${managerIds.length})...`);
        try {
          await applyTenant({
            variables: {
              tenantId,
              manager: fieldManager,
              patchJson: getTenantPatchJson({
                workspaces: [{ name, role: Role.Manager }],
              }),
            },
          });
          outcome.addedManagers++;
        } catch (error) {
          outcome.failures.push({
            kind: 'Manager',
            name: tenantId,
            reason: errorMessage(error),
          });
        }
      }

      if (templates.length === 0) return outcome;

      // Templates can be created only once the workspace namespace exists
      onProgress('Waiting for the workspace namespace...');
      let namespace: string;
      try {
        namespace = await waitForNamespace(name);
      } catch (error) {
        const reason = errorMessage(error);
        templates.forEach(template =>
          outcome.failures.push({
            kind: 'Template',
            name: template.spec?.prettyName ?? template.metadata?.name ?? '',
            reason,
          }),
        );
        return outcome;
      }

      for (const [i, template] of templates.entries()) {
        onProgress(`Copying templates (${i + 1}/${templates.length})...`);
        try {
          await copyTemplate({
            variables: {
              workspaceNamespace: namespace,
              template: buildTemplateCopy(template, name, namespace),
            },
          });
          outcome.copiedTemplates++;
        } catch (error) {
          outcome.failures.push({
            kind: 'Template',
            name: template.spec?.prettyName ?? template.metadata?.name ?? '',
            reason: errorMessage(error),
          });
        }
      }

      return outcome;
    },
    [userId, createWorkspace, applyTenant, copyTemplate, waitForNamespace],
  );
};
