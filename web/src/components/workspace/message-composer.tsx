"use client"

import {
  type ChangeEvent,
  type FormEvent,
  useEffect,
  useRef,
  useState,
} from "react"
import { ArrowUpIcon, FileTextIcon, PaperclipIcon, XIcon } from "lucide-react"

import {
  Attachment,
  AttachmentAction,
  AttachmentActions,
  AttachmentContent,
  AttachmentDescription,
  AttachmentMedia,
  AttachmentTitle,
} from "@/components/ui/attachment"
import {
  InputGroup,
  InputGroupAddon,
  InputGroupButton,
  InputGroupTextarea,
} from "@/components/ui/input-group"
import { Spinner } from "@/components/ui/spinner"
import type { Message } from "@/lib/api/generated/types.gen"
import { sendMessage, uploadMessageAttachment } from "@/lib/clients/engagement"
import { messageAttachmentTypes } from "@/lib/vocabulary"
import { cn } from "@/lib/utils"

import { formatBytes } from "./message-attachment"

const maximumMessageLength = 1_600

const maximumAttachmentBytes = 600 * 1_024

const acceptedAttachmentTypes = new Set(messageAttachmentTypes)

function DraftAttachment({
  file,
  pending,
  onRemove,
}: {
  file: File
  pending: boolean
  onRemove: () => void
}) {
  const isImage = file.type.startsWith("image/")
  const [objectURL, setObjectURL] = useState("")

  useEffect(() => {
    if (!isImage) return
    let nextObjectURL = ""
    const timeout = window.setTimeout(() => {
      nextObjectURL = URL.createObjectURL(file)
      setObjectURL(nextObjectURL)
    }, 0)
    return () => {
      window.clearTimeout(timeout)
      if (nextObjectURL) URL.revokeObjectURL(nextObjectURL)
    }
  }, [file, isImage])

  return (
    <Attachment
      state={pending ? "uploading" : "idle"}
      size="xs"
      className="w-64 max-w-full"
    >
      <AttachmentMedia variant={objectURL ? "image" : "icon"}>
        {objectURL ? (
          // eslint-disable-next-line @next/next/no-img-element -- local draft preview
          <img src={objectURL} alt="" />
        ) : (
          <FileTextIcon aria-hidden="true" />
        )}
      </AttachmentMedia>
      <AttachmentContent>
        <AttachmentTitle>{file.name}</AttachmentTitle>
        <AttachmentDescription>
          {file.type === "application/pdf" ? "PDF" : "Image"} ·{" "}
          {formatBytes(file.size)}
        </AttachmentDescription>
      </AttachmentContent>
      <AttachmentActions>
        <AttachmentAction
          type="button"
          aria-label="Remove attachment"
          disabled={pending}
          onClick={onRemove}
        >
          <XIcon data-icon="inline-start" />
        </AttachmentAction>
      </AttachmentActions>
    </Attachment>
  )
}

export function MessageComposer({
  threadID,
  practiceID,
  locationID,
  destination,
  disabled,
  disabledReason,
  openTaskCount = 0,
  onCloseTasks,
  onSent,
}: {
  threadID: string
  practiceID: string
  locationID: string
  destination: string
  disabled: boolean
  disabledReason: string
  openTaskCount?: number
  onCloseTasks?: () => Promise<string | undefined>
  onSent: (message: Message) => void
}) {
  const [body, setBody] = useState("")
  const [file, setFile] = useState<File>()
  const [pending, setPending] = useState(false)
  const [error, setError] = useState("")
  const fileInput = useRef<HTMLInputElement>(null)
  const textarea = useRef<HTMLTextAreaElement>(null)
  const draftAttempt = useRef<
    | {
        signature: string
        idempotencyKey: string
        attachmentID: string
      }
    | undefined
  >(undefined)

  useEffect(() => {
    const element = textarea.current
    if (!element) return
    element.style.height = "0px"
    element.style.height = `${Math.min(element.scrollHeight, 160)}px`
  }, [body])

  function chooseFile(event: ChangeEvent<HTMLInputElement>) {
    const selected = event.target.files?.[0]
    event.target.value = ""
    setError("")
    if (!selected) return
    draftAttempt.current = undefined
    setFile(undefined)
    if (
      !acceptedAttachmentTypes.has(selected.type) ||
      selected.size > maximumAttachmentBytes
    ) {
      setError("Use one JPEG, PNG, GIF, WebP, or PDF up to 600 KB.")
      return
    }
    setFile(selected)
  }

  async function send(closeTasks: boolean) {
    if (disabled || pending || (!body.trim() && !file)) return
    setPending(true)
    setError("")
    const signature = JSON.stringify({
      practiceID,
      locationID,
      threadID,
      destination: destination.trim(),
      body: body.trim(),
      file: file
        ? [file.name, file.type, file.size, file.lastModified]
        : undefined,
    })
    if (draftAttempt.current?.signature !== signature) {
      draftAttempt.current = {
        signature,
        idempotencyKey: crypto.randomUUID(),
        attachmentID: "",
      }
    }
    const attempt = draftAttempt.current
    let attachmentID = attempt.attachmentID
    if (file && !attachmentID) {
      const upload = await uploadMessageAttachment({ practiceID, locationID, file })
      if (!upload.ok) {
        setPending(false)
        setError("The attachment could not be prepared.")
        return
      }
      attachmentID = upload.data.id
      attempt.attachmentID = attachmentID
    }
    const outcome = await sendMessage({
      practiceID,
      locationID,
      threadID,
      destination: destination.trim(),
      body: body.trim(),
      attachmentID,
      idempotencyKey: attempt.idempotencyKey,
    })
    if (!outcome.ok) {
      setPending(false)
      setError(
        outcome.failure.kind === "conflict"
          ? "This destination cannot be messaged from the selected office."
          : "The message was not queued. Nothing was sent.",
      )
      return
    }
    setBody("")
    setFile(undefined)
    draftAttempt.current = undefined
    onSent(outcome.data.message)
    if (closeTasks && onCloseTasks) {
      const closeError = await onCloseTasks()
      if (closeError) setError(closeError)
    }
    setPending(false)
  }

  function submit(event: FormEvent) {
    event.preventDefault()
    void send(false)
  }

  return (
    <form
      aria-label="Message composer"
      className="bg-background px-3 pb-3 pt-2 sm:px-4"
      onSubmit={(event) => void submit(event)}
    >
      <div className="mx-auto max-w-2xl">
        <InputGroup
          focusStyle="quiet"
          shape="card"
          className="h-auto flex-col items-stretch bg-card shadow-sm"
        >
          {file && (
            <div className="w-full px-3 pt-3">
              <DraftAttachment
                key={`${file.name}:${file.size}:${file.lastModified}`}
                file={file}
                pending={pending}
                onRemove={() => {
                  draftAttempt.current = undefined
                  setFile(undefined)
                }}
              />
            </div>
          )}
          <InputGroupTextarea
              ref={textarea}
              aria-label="Message"
              aria-invalid={Boolean(error)}
              rows={1}
              maxLength={maximumMessageLength}
              placeholder="Message"
              className="max-h-40 min-h-11 px-3.5 pt-3 pb-1 text-sm leading-5"
              value={body}
              disabled={disabled || pending}
              onChange={(event) => setBody(event.target.value)}
              onKeyDown={(event) => {
                if (
                  event.key === "Enter" &&
                  !event.shiftKey &&
                  !event.nativeEvent.isComposing &&
                  event.nativeEvent.keyCode !== 229 &&
                  !window.matchMedia("(pointer: coarse)").matches
                ) {
                  event.preventDefault()
                  event.currentTarget.form?.requestSubmit()
                }
              }}
            />
            <InputGroupAddon align="block-end" className="justify-between px-2 pt-0 pb-2">
              <InputGroupButton
                type="button"
                size="icon-sm"
                className="text-muted-foreground"
                aria-label="Attach one file"
                disabled={disabled || pending}
                onClick={() => fileInput.current?.click()}
              >
                <PaperclipIcon />
              </InputGroupButton>

              <div className="flex items-center gap-1.5">
                {openTaskCount > 0 && onCloseTasks && (
                  <InputGroupButton
                    type="button"
                    size="sm"
                    variant="outline"
                    data-testid="send-and-close"
                    className="h-8 rounded-full px-3 text-xs"
                    disabled={
                      disabled ||
                      pending ||
                      (!body.trim() && !file) ||
                      (!threadID && !destination.trim())
                    }
                    onClick={() => void send(true)}
                  >
                    {openTaskCount === 1
                      ? "Send & close Task"
                      : `Send & close ${openTaskCount}`}
                  </InputGroupButton>
                )}
                <InputGroupButton
                  type="submit"
                  size="icon-sm"
                  variant="default"
                  aria-label="Send message"
                  className="size-8 rounded-full"
                  disabled={
                    disabled ||
                    pending ||
                    (!body.trim() && !file) ||
                    (!threadID && !destination.trim())
                  }
                >
                  {pending ? <Spinner /> : <ArrowUpIcon />}
                </InputGroupButton>
              </div>
            </InputGroupAddon>
        </InputGroup>
        <input
          ref={fileInput}
          type="file"
          className="sr-only"
          accept={[...acceptedAttachmentTypes].join(",")}
          disabled={disabled || pending}
          onChange={chooseFile}
        />
        {body.length >= 1_400 && (
          <p className="mt-1.5 text-right text-xs tabular-nums text-muted-foreground">
            {body.length}/{maximumMessageLength}
          </p>
        )}
        {(disabledReason || error) && (
          <p
            role={error ? "alert" : "status"}
            className={cn(
              "mt-1 text-xs",
              error ? "text-destructive" : "text-muted-foreground",
            )}
          >
            {error || disabledReason}
          </p>
        )}
      </div>
    </form>
  )
}
