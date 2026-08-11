import { StrictMode } from 'react'
import { createRoot } from 'react-dom/client'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { BrowserRouter } from 'react-router-dom'
import { Toaster } from 'sonner'

import { App } from './App'
import { TooltipProvider } from './components/ui/tooltip'
import './index.css'

const queryClient = new QueryClient({
  defaultOptions: {
    queries: {
      staleTime: 10_000,
      refetchOnWindowFocus: true,
      retry: 1,
    },
  },
})

// A redeploy renames the hashed chunks an open tab still points at; the cooldown stops a reload loop.
window.addEventListener('vite:preloadError', () => {
  const last = Number(sessionStorage.getItem('lightmap.chunkReload') ?? 0)
  if (Date.now() - last < 10_000) return
  sessionStorage.setItem('lightmap.chunkReload', String(Date.now()))
  window.location.reload()
})

const container = document.getElementById('root')
if (!container) {
  throw new Error('root element is missing from index.html')
}

createRoot(container).render(
  <StrictMode>
    <QueryClientProvider client={queryClient}>
      <BrowserRouter>
        <TooltipProvider delayDuration={200}>
          <App />
          <Toaster
            theme="dark"
            position="bottom-right"
            toastOptions={{
              classNames: {
                toast: 'border-line bg-overlay text-ink shadow-e3',
                description: 'text-ink-3',
              },
            }}
          />
        </TooltipProvider>
      </BrowserRouter>
    </QueryClientProvider>
  </StrictMode>,
)
