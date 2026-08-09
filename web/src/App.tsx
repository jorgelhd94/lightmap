import { Navigate, Route, Routes } from 'react-router-dom'

import { AppShell } from './components/layout/AppShell'
import { FlowDetailPage } from './components/flow/FlowDetailPage'
import { FlowListPage } from './components/flow/FlowListPage'
import { ProcessDetailPage } from './components/process/ProcessDetailPage'
import { PlanDetailPage } from './components/plan/PlanDetailPage'
import { PlanListPage } from './components/plans/PlanListPage'
import { ProjectsPage } from './components/projects/ProjectsPage'

export function App() {
  return (
    <AppShell>
      <Routes>
        <Route path="/" element={<Navigate to="/plans" replace />} />
        <Route path="/plans" element={<PlanListPage />} />
        <Route path="/plans/:planId" element={<PlanDetailPage />} />
        <Route path="/flows" element={<FlowListPage />} />
        <Route path="/flows/:flowId" element={<FlowDetailPage />} />
        <Route path="/processes/:processId" element={<ProcessDetailPage />} />
        <Route path="/projects" element={<ProjectsPage />} />
        <Route path="*" element={<Navigate to="/plans" replace />} />
      </Routes>
    </AppShell>
  )
}
