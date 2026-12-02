import { useEffect, useMemo, useRef, useState } from 'react';
import { useNavigate } from 'react-router';
import { Button, Search, Select, SelectItem } from '@carbon/react';
import { ChevronDown, ChevronUp } from '@carbon/react/icons';
import { FormattedDate, StatusIcon } from '@tektoncd/dashboard-components';
import {
  getStatus,
  labels as labelConstants,
  runMatchesStatusFilter,
  urls
} from '@tektoncd/dashboard-utils';

export default function RunSwitcher({
  currentName,
  kind = 'TaskRun',
  namespace,
  runs = []
}) {
  const navigate = useNavigate();
  const [open, setOpen] = useState(false);
  const [searchText, setSearchText] = useState('');
  const [statusFilter, setStatusFilter] = useState('all');
  const containerRef = useRef(null);

  useEffect(() => {
    if (!open) return undefined;
    const handleOutside = e => {
      if (containerRef.current && !containerRef.current.contains(e.target)) {
        setOpen(false);
      }
    };
    const handleEsc = e => {
      if (e.key === 'Escape') {
        setOpen(false);
      }
    };
    document.addEventListener('mousedown', handleOutside);
    document.addEventListener('keydown', handleEsc);
    return () => {
      document.removeEventListener('mousedown', handleOutside);
      document.removeEventListener('keydown', handleEsc);
    };
  }, [open]);

  const isTaskRun = kind === 'TaskRun';

  const filteredRuns = useMemo(() => {
    const q = searchText.trim().toLowerCase();
    return [...(runs || [])]
      .sort(
        (a, b) =>
          new Date(b.metadata?.creationTimestamp || 0) -
          new Date(a.metadata?.creationTimestamp || 0)
      )
      .filter(run => {
        if (
          statusFilter !== 'all' &&
          !runMatchesStatusFilter({ run, statusFilter })
        ) {
          return false;
        }
        if (!q) return true;
        const rName = (run.metadata?.name || '').toLowerCase();
        const refName = isTaskRun
          ? (
              run.spec?.taskRef?.name ||
              run.metadata?.labels?.[labelConstants.TASK] ||
              ''
            ).toLowerCase()
          : (
              run.spec?.pipelineRef?.name ||
              run.metadata?.labels?.[labelConstants.PIPELINE] ||
              ''
            ).toLowerCase();
        return rName.includes(q) || refName.includes(q);
      });
  }, [runs, searchText, statusFilter, isTaskRun]);

  function handleSelectRun(run) {
    const runName = run.metadata?.name;
    const runNS = run.metadata?.namespace || namespace || 'default';
    if (!runName) return;
    setOpen(false);
    const targetURL = isTaskRun
      ? urls.taskRuns.byName({ name: runName, namespace: runNS })
      : urls.pipelineRuns.byName({ name: runName, namespace: runNS });
    navigate(targetURL);
  }

  return (
    <div
      ref={containerRef}
      style={{ position: 'relative', display: 'inline-flex' }}
    >
      <Button
        aria-expanded={open}
        hasIconOnly
        iconDescription={isTaskRun ? '切换其他任务执行' : '切换其他流水线执行'}
        kind="ghost"
        onClick={() => setOpen(prev => !prev)}
        renderIcon={open ? ChevronUp : ChevronDown}
        size="sm"
        tooltipPosition="bottom"
      />
      {open && (
        <div
          style={{
            position: 'absolute',
            top: 'calc(100% + 6px)',
            left: 0,
            zIndex: 6000,
            width: '420px',
            maxWidth: '90vw',
            backgroundColor: 'var(--cds-layer-01, #ffffff)',
            border: '1px solid var(--cds-border-subtle-01, #e0e0e0)',
            borderRadius: '8px',
            boxShadow: '0 12px 28px rgba(15, 23, 42, 0.16)',
            padding: '12px',
            fontSize: '0.875rem',
            fontWeight: 400
          }}
        >
          <div
            style={{
              display: 'flex',
              flexDirection: 'column',
              gap: '8px',
              marginBottom: '10px'
            }}
          >
            <Search
              closeButtonLabelText="清除"
              id="run-switcher-search"
              labelText="筛选"
              onChange={e => setSearchText(e.target.value)}
              onClear={() => setSearchText('')}
              placeholder={
                isTaskRun
                  ? '搜索执行名称或任务库名称...'
                  : '搜索执行名称或流水线名称...'
              }
              size="sm"
              value={searchText}
            />
            <Select
              hideLabel
              id="run-switcher-status"
              labelText="状态筛选"
              onChange={e => setStatusFilter(e.target.value)}
              size="sm"
              value={statusFilter}
            >
              <SelectItem text="全部状态" value="all" />
              <SelectItem text="已完成 (Completed)" value="completed" />
              <SelectItem text="运行中 (Running)" value="running" />
              <SelectItem text="失败 (Failed)" value="failed" />
              <SelectItem text="已取消 (Cancelled)" value="cancelled" />
              <SelectItem text="未知 (Unknown)" value="unknown" />
            </Select>
          </div>
          <div
            style={{
              maxHeight: '300px',
              overflowY: 'auto',
              display: 'flex',
              flexDirection: 'column',
              gap: '4px'
            }}
          >
            {filteredRuns.length === 0 ? (
              <div
                style={{
                  padding: '16px',
                  textAlign: 'center',
                  color: 'var(--cds-text-secondary, #525252)',
                  fontSize: '0.8125rem'
                }}
              >
                未找到匹配的记录
              </div>
            ) : (
              filteredRuns.map(run => {
                const rName = run.metadata?.name || '';
                const rNS = run.metadata?.namespace || namespace || 'default';
                const { reason, status } = getStatus(run);
                const refName = isTaskRun
                  ? run.spec?.taskRef?.name ||
                    run.metadata?.labels?.[labelConstants.TASK]
                  : run.spec?.pipelineRef?.name ||
                    run.metadata?.labels?.[labelConstants.PIPELINE];
                const isCurrent = rName === currentName;
                return (
                  <button
                    key={run.metadata?.uid || `${rNS}/${rName}`}
                    onClick={() => handleSelectRun(run)}
                    style={{
                      display: 'flex',
                      alignItems: 'center',
                      justifyContent: 'space-between',
                      gap: '8px',
                      width: '100%',
                      textAlign: 'left',
                      padding: '8px 10px',
                      border: 'none',
                      borderRadius: '6px',
                      cursor: 'pointer',
                      backgroundColor: isCurrent
                        ? 'var(--cds-layer-selected-01, #e0e0e0)'
                        : 'transparent'
                    }}
                    type="button"
                  >
                    <div
                      style={{
                        display: 'flex',
                        alignItems: 'center',
                        gap: '8px',
                        minWidth: 0,
                        flex: 1
                      }}
                    >
                      <StatusIcon reason={reason} status={status} />
                      <div style={{ minWidth: 0, flex: 1 }}>
                        <div
                          style={{
                            fontWeight: isCurrent ? 600 : 500,
                            color: 'var(--cds-text-primary, #161616)',
                            overflow: 'hidden',
                            textOverflow: 'ellipsis',
                            whiteSpace: 'nowrap',
                            fontSize: '0.8125rem'
                          }}
                          title={rName}
                        >
                          {rName}
                        </div>
                        {refName && (
                          <div
                            style={{
                              fontSize: '0.75rem',
                              color: 'var(--cds-text-secondary, #525252)',
                              overflow: 'hidden',
                              textOverflow: 'ellipsis',
                              whiteSpace: 'nowrap'
                            }}
                          >
                            {isTaskRun ? `Task: ${refName}` : `Pipeline: ${refName}`}
                          </div>
                        )}
                      </div>
                    </div>
                    <span
                      style={{
                        fontSize: '0.75rem',
                        color: 'var(--cds-text-helper, #6f6f6f)',
                        whiteSpace: 'nowrap'
                      }}
                    >
                      <FormattedDate
                        date={run.metadata?.creationTimestamp}
                        relative
                      />
                    </span>
                  </button>
                );
              })
            )}
          </div>
        </div>
      )}
    </div>
  );
}
