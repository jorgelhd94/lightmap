import { Navigate, Route, Routes } from 'react-router-dom'

import { AppShell } from './components/layout/AppShell'
import { PlanDetailPage } from './components/plan/PlanDetailPage'
import { PlanListPage } from './components/plans/PlanListPage'

export function App() {
  return (
    <AppShell>
      <Routes>
        <Route path="/" element={<Navigate to="/plans" replace />} />
        <Route path="/plans" element={<PlanListPage />} />
        <Route path="/plans/:planId" element={<PlanDetailPage />} />
        <Route path="*" element={<Navigate to="/plans" replace />} />
      </Routes>
    </AppShell>
  )
}
