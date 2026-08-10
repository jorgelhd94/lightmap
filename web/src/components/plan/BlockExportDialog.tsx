import { Check, Copy, Download } from 'lucide-react'
import { useEffect, useState } from 'react'
import { toast } from 'sonner'

import { Spinner } from '@/components/common/States'
import { Button } from '@/components/ui/button'
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog'
import { ToggleGroup, ToggleGroupItem } from '@/components/ui/toggle-group'
import {
  copyImage,
  downloadImage,
  imageFilename,
  renderBlockImage,
  type BlockImage,
} from '@/lib/blockImage'
import { cn } from '@/lib/utils'

const SCALES = [1, 2, 3] as const

interface BlockExportDialogProps {
  /** The DOM node to draw. Null keeps the dialog closed. */
  card: HTMLElement | null
  /** What the block is about — it names the dialog and the downloaded file. */
  label: string
  onClose: () => void
}

/** Renders a block into a PNG and offers it twice: as a download, or straight onto the clipboard. */
export function BlockExportDialog({ card, label, onClose }: BlockExportDialogProps) {
  const [scale, setScale] = useState(2)
  const [attempt, setAttempt] = useState(0)
  const [image, setImage] = useState<BlockImage | null>(null)
  const [pending, setPending] = useState(false)
  const [error, setError] = useState<string | null>(null)
  const [copied, setCopied] = useState(false)

  useEffect(() => {
    if (!card) {
      setImage((old) => {
        if (old) URL.revokeObjectURL(old.url)
        return null
      })
      setError(null)
      setCopied(false)
      return
    }

    let stale = false
    setPending(true)
    setError(null)
    renderBlockImage(card, scale)
      .then((next) => {
        if (stale) return URL.revokeObjectURL(next.url)
        setImage((old) => {
          if (old) URL.revokeObjectURL(old.url)
          return next
        })
      })
      .catch((cause) => {
        if (!stale) setError(cause instanceof Error ? cause.message : 'Could not render the block')
      })
      .finally(() => {
        if (!stale) setPending(false)
      })
    return () => {
      stale = true
    }
  }, [card, scale, attempt])

  const copy = async () => {
    if (!image) return
    try {
      await copyImage(image)
      setCopied(true)
      window.setTimeout(() => setCopied(false), 1600)
    } catch (cause) {
      toast.error(cause instanceof Error ? cause.message : 'Could not copy the image')
    }
  }

  return (
    <Dialog open={card !== null} onOpenChange={(next) => !next && onClose()}>
      <DialogContent className="border-line bg-surface sm:max-w-2xl">
        <DialogHeader>
          <DialogTitle className="text-base">Export as image</DialogTitle>
          <DialogDescription className="text-sm">
            Captured as it looks in the document, framed on the plan&rsquo;s background.
          </DialogDescription>
          <p className="truncate font-mono text-xs text-ink-2">{label}</p>
        </DialogHeader>

        <figure className="overflow-hidden rounded-lg border border-line bg-canvas">
          {image ? (
            <img
              src={image.url}
              alt={`PNG preview of ${label}`}
              className={cn(
                'mx-auto block max-h-[55vh] w-auto max-w-full object-contain transition-opacity',
                pending && 'opacity-40',
              )}
            />
          ) : error ? (
            <div className="flex flex-col items-center gap-3 px-4 py-12">
              <p role="alert" className="text-sm text-danger">
                {error}
              </p>
              <Button variant="outline" size="sm" onClick={() => setAttempt((tries) => tries + 1)}>
                Try again
              </Button>
            </div>
          ) : (
            <Spinner label="Rendering the block…" className="py-14" />
          )}
        </figure>

        <div className="flex items-center justify-between gap-4">
          <p className="text-2xs text-ink-3" aria-live="polite">
            {pending
              ? `Rendering at ${scale}×…`
              : image
                ? `PNG · ${image.width} × ${image.height} px · ${formatBytes(image.blob.size)}`
                : ''}
          </p>
          <div className="flex items-center gap-2">
            <span className="text-2xs text-ink-3">Scale</span>
            <ToggleGroup
              type="single"
              variant="outline"
              size="sm"
              value={String(scale)}
              onValueChange={(next) => next && setScale(Number(next))}
              aria-label="Export scale"
            >
              {SCALES.map((step) => (
                <ToggleGroupItem key={step} value={String(step)} className="px-2.5 text-xs">
                  {step}×
                </ToggleGroupItem>
              ))}
            </ToggleGroup>
          </div>
        </div>

        <DialogFooter>
          <Button variant="outline" disabled={!image || pending} onClick={copy}>
            {copied ? <Check /> : <Copy />}
            {copied ? 'Copied' : 'Copy PNG'}
          </Button>
          <Button
            disabled={!image || pending}
            onClick={() => image && downloadImage(image, imageFilename(label))}
          >
            <Download />
            Download PNG
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  )
}

function formatBytes(bytes: number): string {
  if (bytes < 1024 * 1024) return `${Math.max(1, Math.round(bytes / 1024))} KB`
  return `${(bytes / (1024 * 1024)).toFixed(1)} MB`
}
