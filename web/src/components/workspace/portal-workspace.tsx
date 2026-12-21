"use client"

import {
  type ReactNode,
  useEffect,
  useState,
  useSyncExternalStore,
} from "react"
import dynamic from "next/dynamic"
import { useRouter } from "next/navigation"
import {
  CheckIcon,
  ChevronsUpDownIcon,
  MapPinIcon,
  PanelRightCloseIcon,
  WifiOffIcon,
} from "lucide-react"

import { AcuityMark } from "@/components/acuity-mark"
import { Alert, AlertDescription, AlertTitle } from "@/components/ui/alert"
import { Button } from "@/components/ui/button"
import {
  Popover,
  PopoverContent,
  PopoverDescription,
  PopoverHeader,
  PopoverTitle,
  PopoverTrigger,
} from "@/components/ui/popover"
import {
  SidebarInset,
  SidebarProvider,
  useSidebar,
} from "@/components/ui/sidebar"
import { Skeleton } from "@/components/ui/skeleton"
import {
  CallingDock,
  CallingFailureStatus,
} from "@/components/workspace/calling-dock"
import { AIInteractionContext } from "@/components/workspace/ai-interaction-context"
import { PatientActions, PatientIdentity, senderRoute } from "@/components/workspace/patient-bar"
import { type ExpandedTask, PatientTasksPanel } from "@/components/workspace/patient-tasks-panel"
import { callContactName } from "@/components/workspace/call-workspace"
import { MessageConversation } from "@/components/workspace/message-conversation"
import { TextReviewCard, textReviewKey } from "@/components/workspace/text-conversation-action"
import { DetailsAbovePatientTasks, reviewedInConversation, TaskCallContext } from "@/components/workspace/task-call-context"
import { TaskCallAction } from "@/components/workspace/task-call-action"
import { WorkspaceNavRail } from "@/components/workspace/workspace-nav-rail"
import { CallingRailControl } from "@/components/workspace/workspace-rail-button"
import { WorkspaceRail } from "@/components/workspace/workspace-rail"
import { commandCenterPages, manageAgentPages, practiceAnalyticsPages, type CommandCenterPage, type PracticeAnalyticsPage } from "@/components/workspace/analytics-navigation"
import { WorkspaceTopBar } from "@/components/workspace/workspace-page-header"
import { WorkspaceWindowFailure } from "@/components/workspace/workspace-window-failure"
import { WorkEmptyState } from "@/components/workspace/work-empty-state"
import type {
  AccessDiscovery,
  CallingCall,
  Task,
} from "@/lib/api/generated/types.gen"
import { authClient } from "@/lib/auth-client"
import { workspaceScopeForCall } from "@/lib/calling/workspace-scope"
import { cn } from "@/lib/utils"
import { canViewPracticeAnalytics } from "@/lib/booking-analytics"
import { nextAfterClose } from "@/lib/patient-work"
import { useLiveRefresh } from "@/lib/data/queries"
import {
  parseWorkspaceLocation,
  workspaceLocationSearch,
} from "@/lib/workspace-location"
import type { NumberHistory } from "@/lib/workspace-history"
import {
  createWorkspaceProjection,
  isWorkView,
  type WorkspaceProjectionIntent,
} from "@/lib/workspace-projection"
import {
  createWorkspaceAuthorityAdapter,
  createWorkspaceRealtimeAdapter,
} from "@/lib/workspace-projection-http"

const PracticeAnalytics = dynamic(
  () => import("@/components/workspace/practice-analytics").then(module => module.PracticeAnalytics),
  { loading: () => <Skeleton aria-label="Loading booking analytics" className="m-6 h-72" /> },
)

const ManageAgent = dynamic(() => import("@/components/workspace/manage-agent").then(module => module.ManageAgent))

const OperatorAnalytics = dynamic(
  () =>
    import("@/components/workspace/operator-analytics").then(
      (module) => module.OperatorAnalytics,
    ),
  {
    loading: () => (
      <div
        role="status"
        aria-label="Loading analytics workspace"
        aria-busy="true"
        className="flex min-h-0 flex-1 bg-background p-4 sm:p-6 lg:p-8"
      >
        <Skeleton className="h-40 w-full rounded-xl" />
      </div>
    ),
  },
)

export function PortalWorkspace({ defaultSidebarOpen = true }: { defaultSidebarOpen?: boolean } = {}) {
  const router = useRouter()
  const session = authClient.useSession()
  const sessionID = session.data?.session.id
  const [projection] = useState(() =>
    createWorkspaceProjection({
      authority: createWorkspaceAuthorityAdapter(),
      realtime: createWorkspaceRealtimeAdapter(),
      preferences: {
        read: (key) => {
          try {
            return window.localStorage.getItem(key)
          } catch {
            return null
          }
        },
        write: (key, value) => {
          try {
            window.localStorage.setItem(key, value)
          } catch {
          }
        },
      },
      navigation: {
        read: () => parseWorkspaceLocation(window.location.search),
        write: (location, mode) => {
          const url = `${workspacePath}${workspaceLocationSearch(location)}`
          if (mode === "push") window.history.pushState(null, "", url)
          else window.history.replaceState(null, "", url)
        },
      },
      environment: {
        clock: {
          setTimeout: (callback, milliseconds) =>
            window.setTimeout(callback, milliseconds),
          clearTimeout: (id) => window.clearTimeout(id),
        },
      },
    }),
  )
  const state = useSyncExternalStore(
    projection.subscribe,
    projection.getSnapshot,
    projection.getSnapshot,
  )
  const [taskCallRequest, setTaskCallRequest] = useState<{
    id: string
    taskID: string
  }>()
  const [taskCallError, setTaskCallError] = useState({ taskID: "", message: "" })
  const [numberHistory, setNumberHistory] = useState<NumberHistory>()
  const [routeChoice, setRouteChoice] = useState({ phone: "", id: "" })
  const [reviewedTextKey, setReviewedTextKey] = useState("")
  const [commandCenterPage, setCommandCenterPage] = useState<CommandCenterPage>("calls")
  const [analyticsPage, setAnalyticsPage] = useState<PracticeAnalyticsPage>("bookings")
  useLiveRefresh({
    workspaceVersion: state.workspace?.version,
    detailRevision: state.detailRevision,
  })

  useEffect(() => {
    if (session.isPending) return
    if (!sessionID) {
      router.replace(signInURL())
      return
    }
    void projection.start()
  }, [projection, router, session.isPending, sessionID])

  useEffect(() => () => projection.stop(), [projection])

  useEffect(() => {
    const navigationChanged = () => {
      if (window.location.pathname === workspacePath) {
        void projection.dispatch({ type: "navigation-changed" })
      }
    }
    window.addEventListener("popstate", navigationChanged)
    return () => window.removeEventListener("popstate", navigationChanged)
  }, [projection])

  useEffect(() => {
    const visibilityChanged = () => {
      void projection.dispatch({ type: "visibility-changed" })
    }
    document.addEventListener("visibilitychange", visibilityChanged)
    return () =>
      document.removeEventListener("visibilitychange", visibilityChanged)
  }, [projection])

  if (
    session.isPending ||
    (state.loadState === "loading" && !state.discovery)
  ) {
    return <WorkspaceLoading />
  }
  if (state.loadState === "unauthenticated") {
    return (
      <WorkspaceFailure
        title="Session expired"
        description="Sign in again to reconstruct your authorized workspace."
        action="Return to sign in"
        onAction={() => void router.push(signInURL())}
      />
    )
  }
  if (state.loadState === "unauthorized") {
    return (
      <WorkspaceFailure
        title="Workspace access unavailable"
        description="Your identity is valid, but current Practice or Location authority is not available."
        action="Return to sign in"
        onAction={() =>
          void authClient.signOut().then((result) => {
            if (!result.error) router.push("/sign-in")
          })
        }
      />
    )
  }
  if (!state.discovery) {
    return (
      <WorkspaceFailure
        title="Workspace temporarily disconnected"
        description="No data was reconstructed. Retry the authoritative request when the service is available."
        action="Retry"
        onAction={() => void projection.dispatch({ type: "retry" })}
      />
    )
  }

  const discovery = state.discovery
  const practice =
    discovery.practices.find(
      (item) => item.id === state.scope.practiceID,
    ) ?? discovery.practices[0]
  if (!practice) {
    return (
      <WorkspaceFailure
        title="Workspace access unavailable"
        description="No authorized Practice is available for this identity."
        action="Return to sign in"
        onAction={() => void router.push("/sign-in")}
      />
    )
  }
  const contextPanelLabel =
    state.selection.contextView === "task"
      ? "Task context"
      : state.selection.contextView === "call"
        ? "Call context"
        : state.selection.contextView === "ai-call"
          ? "AI call context"
          : "Patient Tasks"
  const callingShell = (
    children: (
      activeCall: CallingCall | undefined,
      callingOccupied: boolean,
    ) => ReactNode,
  ) => (
    <SidebarProvider defaultOpen={defaultSidebarOpen} className="bg-sidebar">
      <CallingDock
        key={discovery.actor.subject}
        actorSubject={discovery.actor.subject}
        practiceID={state.scope.practiceID}
        taskCallRequest={taskCallRequest}
        onTaskCallHandled={(requestID, requestError) => {
          setTaskCallError({
            taskID: taskCallRequest?.id === requestID ? taskCallRequest.taskID : "",
            message: requestError ?? "",
          })
          setTaskCallRequest((current) =>
            current?.id === requestID ? undefined : current,
          )
        }}
        onCallScope={(call) => {
          const scope = workspaceScopeForCall(
            discovery,
            state.scope.practiceID,
            state.scope.locationScopeID,
            call,
          )
          if (scope) {
            void projection.dispatch({
              type: "select-scope",
              practiceID: scope.practiceID,
              locationScopeID: scope.locationID,
            })
          }
        }}
        onCallConnected={(call) =>
          void projection.dispatch({ type: "call-connected", call })
        }
        onDisposition={(result) =>
          void projection.dispatch({ type: "call-disposition", result })
        }
      >
        {children}
      </CallingDock>
    </SidebarProvider>
  )

  if (state.loadState === "loading" && !state.workspace) {
    return callingShell(() => <WorkspaceLoading />)
  }
  if (state.loadState === "unavailable" || !state.workspace) {
    return callingShell(() => (
      <WorkspaceFailure
        title="Workspace temporarily disconnected"
        description="No data was reconstructed. Retry the authoritative request when the service is available."
        action="Retry"
        onAction={() => void projection.dispatch({ type: "retry" })}
      />
    ))
  }

  const workspace = state.workspace
  const selectedTask = state.selection.task
  const selectedEngagement = state.selection.engagement
  const selectedAIInteractionID = state.selection.aiInteractionID
  const historicalCall = state.selection.historicalCall
  const contextView = state.selection.contextView
  const taskInFocus = contextView === "task" || contextView === "patient-tasks"
  const textTask = taskInFocus && selectedTask && reviewedInConversation(selectedTask) ? selectedTask : undefined
  const contextPanelOpen = state.selection.contextPanelOpen
  const view = state.selection.view
  const nextTask = (after: Task) =>
    nextAfterClose({
      before: state.patients.items,
      after: state.patients.items,
      phone: after.phone,
      closedTaskIDs: [after.id],
    })

  return callingShell((activeCall, callingOccupied) => {
    const sendIntent = (intent: WorkspaceProjectionIntent) => {
      if (intent.type === "select-task" && activeCall) {
        void projection.dispatch({ ...intent, rememberForCall: true })
        return
      }
      void projection.dispatch(intent)
    }
    const shownCall = historicalCall ?? activeCall
    const onLiveCall = Boolean(activeCall) && !historicalCall
    const route = selectedEngagement
      ? senderRoute(selectedEngagement, routeChoice.phone === selectedEngagement.phone ? routeChoice.id : "")
      : ""
    const callName = contextPanelOpen && contextView === "call" && shownCall
      ? callContactName(shownCall)
      : undefined
    const patientTasksListed = contextPanelOpen &&
      (contextView === "patient-tasks" || (onLiveCall && contextView === "call"))
    const patientTasks = (
      phone: string,
      placement: {
        className: string
        expanded?: ExpandedTask
        callTaskID?: string
        titlesOpenTasks: boolean
      },
    ) => (
      <PatientTasksPanel
        key={phone}
        practiceID={state.scope.practiceID}
        phone={phone}
        expanded={placement.expanded}
        callTaskID={placement.callTaskID}
        completion={state.completion}
        className={placement.className}
        onComplete={(task, reason) => sendIntent({ type: "complete-task", task, reason })}
        onOpen={placement.titlesOpenTasks ? (task) => sendIntent({ type: "select-task", task }) : undefined}
        opensReviews={!activeCall}
        onTaskUpdated={(task) => void projection.dispatch({ type: "task-committed", task })}
      />
    )
    const locationControl = (
      <WorkspaceSelector
        discovery={discovery}
        practiceID={state.scope.practiceID}
        locationScopeID={state.scope.locationScopeID}
        disabled={callingOccupied}
        onSelect={(practiceID, locationScopeID) =>
          void projection.dispatch({ type: "select-scope", practiceID, locationScopeID })
        }
      />
    )
    const section = view === "manage-agent" ? "Home" : view === "analytics" ? "Analytics" : view === "operator-analytics" ? "Command Center" : "Work"
    const page = view === "manage-agent" && state.selection.agentPage !== "home"
      ? manageAgentPages.find((item) => item.value === state.selection.agentPage)?.label
      : view === "analytics" ? practiceAnalyticsPages.find((item) => item.value === analyticsPage)?.label
      : view === "operator-analytics" ? commandCenterPages.find((item) => item.value === commandCenterPage)?.label
      : undefined
    return (
      <>
        <WorkspaceNavRail
          projection={state}
          onIntent={sendIntent}
          availabilityControl={
            <CallingRailControl
              workActive={isWorkView(view)}
            />
          }
        />
        <div className={workspaceColumn}>
        <div data-testid="workspace-panel" className={cn("relative flex-col overflow-hidden", workspacePanel)}>
          <WorkspaceTopBar
            section={section}
            page={view === "engagement" && selectedEngagement ? (
              <PatientIdentity
                key={selectedEngagement.phone}
                engagement={selectedEngagement}
                practiceID={state.scope.practiceID}
                route={route}
                onRoute={(id) => setRouteChoice({ phone: selectedEngagement.phone, id })}
                callName={callName}
              />
            ) : page}
            onSection={view === "manage-agent" ? () => sendIntent({ type: "select-manage-agent", page: "home" }) : undefined}
          >
            {view === "engagement" && selectedEngagement && (
              <PatientActions
                key={selectedEngagement.phone}
                engagement={selectedEngagement}
                practiceID={state.scope.practiceID}
                route={route}
                callError={taskCallError.taskID && taskCallError.taskID === selectedTask?.id ? taskCallError.message : ""}
                callAction={selectedTask && selectedTask.state === "OPEN" && taskInFocus ? (blockedReason) => (
                        <TaskCallAction key={`call:${selectedTask.id}`} task={selectedTask} blockedReason={blockedReason} pending={Boolean(taskCallRequest)} onCall={(task) => {
                          setTaskCallError({ taskID: "", message: "" })
                          void projection.dispatch({ type: "remember-return-task", taskID: task.id })
                          setTaskCallRequest({ id: window.crypto.randomUUID(), taskID: task.id })
                        }} />
                      ) : undefined}
                patientTasksOpen={patientTasksListed}
                onPatientTasks={() =>
                  void projection.dispatch(
                    patientTasksListed
                      ? { type: "close-context" }
                      : onLiveCall
                        ? { type: "return-to-call" }
                        : { type: "open-patient-tasks" },
                  )
                }
              />
            )}
          </WorkspaceTopBar>
          <div className="relative flex min-h-0 flex-1 overflow-clip">
          <WorkspaceRail
            projection={state}
            commandCenterPage={commandCenterPage}
            onCommandCenterPage={setCommandCenterPage}
            analyticsPage={analyticsPage}
            onAnalyticsPage={setAnalyticsPage}
            onIntent={sendIntent}
            callingStatus={<CallingFailureStatus />}
            locationControl={locationControl}
          />
          <SidebarInset
            data-testid="mounted-workspace"
            data-connection={state.connection}
            data-workspace-version={workspace.version}
            className="h-full min-h-0 min-w-0 overflow-hidden"
          >
            {view === "analytics" && canViewPracticeAnalytics(discovery, state.scope.practiceID) ? (
              <PracticeAnalytics
                metric={analyticsPage}
                key={state.scope.practiceID}
                practiceID={state.scope.practiceID}
                locationScopeID={state.scope.locationScopeID}
              />
            ) : view === "manage-agent" ? (
              <ManageAgent
                key={`${state.scope.practiceID}:${state.scope.locationScopeID}`}
                actorSubject={discovery.actor.subject}
                practiceID={state.scope.practiceID}
                locationScopeID={state.scope.locationScopeID}
                locations={discovery.practices.find(practice => practice.id === state.scope.practiceID)?.locations ?? []}
                page={state.selection.agentPage}
                onPage={(page) => sendIntent({ type: "select-manage-agent", page })}
              />
            ) : view === "operator-analytics" && discovery.platformOperator ? (
              <OperatorAnalytics
                tab={commandCenterPage}
                practiceID={state.scope.practiceID}
                locationScopeID={state.scope.locationScopeID}
              />
            ) : view === "engagement" && selectedEngagement ? (
              <div className="relative flex min-h-0 flex-1 bg-background">
                <section key={selectedEngagement.phone} className="flex min-h-0 min-w-0 flex-1 flex-col">
                  <MessageConversation
                    phone={selectedEngagement.phone}
                    practiceID={state.scope.practiceID}
                    locationID={route}
                    reviewKey={textReviewKey(textTask)}
                    onReviewed={setReviewedTextKey}
                    selectedTaskID={
                      contextPanelOpen && contextView === "task"
                        ? selectedTask?.id
                        : undefined
                    }
                    selectedCallID={
                      contextPanelOpen && contextView === "call"
                        ? shownCall?.id
                        : undefined
                    }
                    selectedAIInteractionID={
                      contextPanelOpen && contextView === "ai-call"
                        ? selectedAIInteractionID
                        : undefined
                    }
                    onTaskCreated={(task) =>
                      void projection.dispatch({ type: "task-committed", task })
                    }
                    onTaskOpen={(task) =>
                      void projection.dispatch(
                        contextPanelOpen && contextView === "task" &&
                        selectedTask?.id === task.id
                          ? { type: "close-context" }
                          : { type: "open-task-context", task },
                      )
                    }
                    onCallOpen={(callID) =>
                      void projection.dispatch({ type: "open-call-context", callID })
                    }
                    onAIInteractionOpen={(interactionID) =>
                      void projection.dispatch({
                        type: "open-ai-context",
                        interactionID,
                      })
                    }
                    onHistoryChange={setNumberHistory}
                  />
                </section>
                <aside
                  aria-label={contextPanelLabel}
                  aria-hidden={!contextPanelOpen}
                  data-state={contextPanelOpen ? "open" : "closed"}
                  data-testid="context-panel"
                  inert={!contextPanelOpen}
                  className={cn(
                    "absolute top-2 right-2 flex h-fit max-h-[calc(100%-1rem)] w-[calc(100%-1rem)] max-w-[20rem] self-start flex-col overflow-hidden rounded-2xl border bg-popover shadow-lg transition-[width,opacity,transform,border-color,box-shadow] duration-200 ease-out motion-reduce:transition-none lg:relative lg:inset-auto lg:h-auto lg:max-h-none lg:max-w-none lg:shrink-0 lg:self-stretch lg:overflow-visible lg:rounded-none lg:border-0 lg:bg-transparent lg:shadow-none",
                    contextPanelOpen
                      ? "translate-x-0 opacity-100 lg:w-80"
                      : "pointer-events-none translate-x-4 border-transparent opacity-0 shadow-none lg:w-0",
                  )}
                  onTransitionEnd={(event) => {
                    if (event.currentTarget === event.target) {
                      void projection.dispatch({ type: "context-transition-ended" })
                    }
                  }}
                >
                  <Button
                    type="button"
                    variant="ghost"
                    size="icon-sm"
                    className="absolute top-3 right-3 z-10 lg:top-5 lg:right-5"
                    aria-label="Close context panel"
                    onClick={() => void projection.dispatch({ type: "close-context" })}
                  >
                    <PanelRightCloseIcon />
                  </Button>
                  <div className="flex min-h-0 w-full flex-1 flex-col pb-[var(--calling-dock-clearance,0px)] lg:w-80 lg:py-3 lg:pr-3">
                    {contextView === "patient-tasks" ? (
                      patientTasks(selectedEngagement.phone, {
                        className: "flex-1",
                        titlesOpenTasks: true,
                      })
                    ) : contextView === "ai-call" ? (
                      <DetailsAbovePatientTasks
                        patientTasks={patientTasks(selectedEngagement.phone, {
                          className: "max-h-80 shrink-0 border-t",
                          titlesOpenTasks: true,
                        })}
                      >
                        <AIInteractionContext
                          detail={state.selection.aiInteraction}
                          loading={state.selection.aiInteractionLoading}
                          error={state.selection.aiInteractionError}
                        />
                      </DetailsAbovePatientTasks>
                    ) : contextView === "task" && state.selection.taskError ? (
                      <div className="flex-1 p-4">
                        <WorkspaceWindowFailure
                          message={state.selection.taskError}
                          onRetry={() =>
                            void projection.dispatch({ type: "retry" })
                          }
                        />
                      </div>
                    ) : (
                      <TaskCallContext
                        task={selectedTask}
                        nextTask={selectedTask ? nextTask(selectedTask) : undefined}
                        onSelectTask={(task) => sendIntent({ type: "select-task", task })}
                        activeCall={shownCall}
                        callControlsShowing={onLiveCall}
                        view={contextView}
                        numberHistory={
                          numberHistory && numberHistory.phone === selectedTask?.phone
                            ? numberHistory.items
                            : undefined
                        }
                        onTaskUpdated={(task) =>
                          void projection.dispatch({ type: "task-committed", task })
                        }
                        onOpenTask={(task) => sendIntent({ type: "select-task", task })}
                        patientTasks={(phone, placement) =>
                          patientTasks(phone, placement.beside === "call"
                            ? { className: onLiveCall ? "shrink-0 pt-0" : "shrink-0 border-t", callTaskID: placement.callTaskID, titlesOpenTasks: false }
                            : {
                                className: "flex-1",
                                expanded: placement.expanded ?? (textTask ? {
                                  task: textTask,
                                  content: (
                                    <TextReviewCard
                                      key={textTask.id}
                                      task={textTask}
                                      reviewed={reviewedTextKey === textReviewKey(textTask)}
                                      onUpdated={(task) => sendIntent({ type: "task-committed", task })}
                                      onNext={!activeCall && nextTask(textTask) ? () => { const next = nextTask(textTask); if (next) sendIntent({ type: "select-task", task: next }) } : undefined}
                                    />
                                  ),
                                } : undefined),
                                titlesOpenTasks: true,
                              })
                        }
                        onReturnToCall={() => {
                          if (activeCall) {
                            void projection.dispatch({ type: "return-to-call" })
                          }
                        }}
                      />
                    )}
                  </div>
                </aside>
              </div>
            ) : (
              <WorkEmptyState projection={state} />
            )}
          </SidebarInset>
          </div>
        </div>
        </div>
      </>
    )
  })
}

const workspacePath = "/workspace"

function signInURL() {
  return `/sign-in?${new URLSearchParams({ next: `${window.location.pathname}${window.location.search}` })}`
}

function WorkspaceSelector({
  discovery,
  practiceID,
  locationScopeID,
  disabled,
  onSelect,
}: {
  discovery: AccessDiscovery
  practiceID: string
  locationScopeID: string
  disabled: boolean
  onSelect: (practiceID: string, locationID: string) => void
}) {
  const [open, setOpen] = useState(false)
  const { isMobile, setOpenMobile } = useSidebar()
  const practice =
    discovery.practices.find((item) => item.id === practiceID) ??
    discovery.practices[0]
  if (!practice) return null
  const multiplePractices = discovery.practices.length > 1
  const locationLabel = locationScopeID
    ? (practice.locations.find((item) => item.id === locationScopeID)?.name ??
      "Office")
    : "All offices"

  function select(nextPracticeID: string, nextLocationID: string) {
    onSelect(nextPracticeID, nextLocationID)
    setOpen(false)
    if (isMobile) setOpenMobile(false)
  }

  return (
    <Popover
      open={!disabled && open}
      onOpenChange={(nextOpen) => {
        if (!disabled) setOpen(nextOpen)
      }}
    >
      <PopoverTrigger
        render={
          <Button
            aria-label="Workspace selector"
            variant="ghost"
            size="sm"
            disabled={disabled}
            className={cn("h-8 w-full min-w-0 justify-start gap-2 px-2 hover:bg-sidebar-accent", multiplePractices && "h-auto py-1.5")}
            title={`${practice.name}: ${locationLabel}`}
          />
        }
      >
        <MapPinIcon className="text-muted-foreground" />
        {multiplePractices ? (
          <span className="flex min-w-0 flex-col items-start text-left leading-tight">
            <span className="w-full truncate font-medium">{practice.name}</span>
            <span className="w-full truncate text-xs text-muted-foreground">{locationLabel}</span>
          </span>
        ) : (
          <span className="truncate font-medium">{locationLabel}</span>
        )}
        <ChevronsUpDownIcon className="ml-auto text-muted-foreground" />
      </PopoverTrigger>
      <PopoverContent align="start" className="w-80">
        <PopoverHeader>
          <PopoverTitle>Workspace</PopoverTitle>
          <PopoverDescription>
            Choose an authorized Practice and Location.
          </PopoverDescription>
        </PopoverHeader>
        <div className="flex max-h-80 flex-col gap-3 overflow-y-auto">
          {discovery.practices.map((item) => (
            <div key={item.id} className="flex flex-col gap-1">
              <p className="px-2 font-medium">{item.name}</p>
              {item.locations.length > 1 && (
                <Button
                  type="button"
                  size="sm"
                  variant="ghost"
                  className="w-full justify-start"
                  aria-current={
                    item.id === practiceID && !locationScopeID
                      ? "page"
                      : undefined
                  }
                  onClick={() => select(item.id, "")}
                >
                  {item.id === practiceID && !locationScopeID && (
                    <CheckIcon data-icon="inline-start" />
                  )}
                  All offices
                </Button>
              )}
              {item.locations.map((location) => {
                const selected =
                  item.id === practiceID && location.id === locationScopeID
                return (
                  <Button
                    key={location.id}
                    type="button"
                    size="sm"
                    variant="ghost"
                    className="w-full justify-start"
                    aria-current={selected ? "page" : undefined}
                    onClick={() => select(item.id, location.id)}
                  >
                    {selected && <CheckIcon data-icon="inline-start" />}
                    {location.name}
                  </Button>
                )
              })}
            </div>
          ))}
        </div>
      </PopoverContent>
    </Popover>
  )
}

const workspaceColumn = "flex h-svh min-w-0 flex-1 flex-col"
const workspacePanel = "flex min-h-0 min-w-0 flex-1 bg-background md:my-2 md:mr-2 md:rounded-xl md:border md:border-sidebar-border md:shadow-xs"

function WorkspaceLoading() {
  return (
    <div className="flex min-h-svh w-full bg-sidebar" aria-busy="true">
      <div className="w-16 shrink-0" />
      <div className={workspaceColumn}>
        <main data-testid="workspace-panel" className={cn("items-center justify-center", workspacePanel)}>
          <div role="status" className="animate-pulse text-muted-foreground motion-reduce:animate-none">
            <AcuityMark className="size-12" />
            <span className="sr-only">Loading Acuity workspace</span>
          </div>
        </main>
      </div>
    </div>
  )
}

function WorkspaceFailure({
  title,
  description,
  action,
  onAction,
}: {
  title: string
  description: string
  action: string
  onAction: () => void
}) {
  return (
    <main className="flex min-h-svh items-center justify-center bg-background p-6">
      <Alert className="max-w-md" variant="destructive">
        <WifiOffIcon />
        <AlertTitle>{title}</AlertTitle>
        <AlertDescription>
          <p>{description}</p>
          <Button className="mt-4" variant="outline" onClick={onAction}>
            {action}
          </Button>
        </AlertDescription>
      </Alert>
    </main>
  )
}
