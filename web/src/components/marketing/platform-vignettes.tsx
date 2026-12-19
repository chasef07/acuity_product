import styles from "./platform.module.css"

type Row = { label: string; detail?: string; mark?: string; flag?: boolean }
type Message = { who: string; text: string; side: "left" | "right" }

export type Vignette = { title: string; meta?: string } & (
  | { rows: Row[]; thread?: never }
  | { thread: Message[]; rows?: never }
)

export function VignettePanel({ vignette }: { vignette: Vignette }) {
  return (
    <div className={styles.vignette}>
      <p className={styles.vignetteTitle}>
        <span>{vignette.title}</span>
        {vignette.meta ? <span>{vignette.meta}</span> : null}
      </p>
      {vignette.rows ? (
        <ul className={styles.vignetteRows}>
          {vignette.rows.map((row) => (
            <li key={row.label}>
              <span>
                {row.label}
                {row.detail ? <span className={styles.vignetteDetail}>{row.detail}</span> : null}
              </span>
              {row.mark ? (
                <span className={styles.vignetteMark} data-flag={row.flag || undefined}>
                  {row.mark}
                </span>
              ) : null}
            </li>
          ))}
        </ul>
      ) : (
        <ul className={styles.vignetteThread}>
          {vignette.thread.map((message) => (
            <li data-side={message.side} key={message.text}>
              <span className={styles.vignetteDetail}>{message.who}</span>
              {message.text}
            </li>
          ))}
        </ul>
      )}
    </div>
  )
}

export const vignettes = {
  answerCall: {
    title: "Incoming call",
    meta: "7:42 PM",
    thread: [
      { who: "Caller", text: "Hi, do you take Aetna? I need a new-patient visit.", side: "left" },
      { who: "Acuity Agent", text: "Yes, we accept Aetna PPO. Mornings or afternoons work better for you?", side: "right" },
    ],
  },
  booked: {
    title: "Booked in AdvancedMD",
    meta: "Confirmed",
    rows: [
      { label: "Provider", mark: "Dr. Patel" },
      { label: "Location", mark: "Main Street" },
      { label: "Type", mark: "New patient · 40 min" },
      { label: "Time", mark: "Tue 9:20 AM" },
    ],
  },
  schedulingRules: {
    title: "Scheduling rules",
    rows: [
      { label: "New patients", mark: "Dr. Patel or Dr. Kim" },
      { label: "Post-op checks", mark: "Same surgeon only" },
      { label: "Pediatrics", mark: "Main Street, mornings" },
      { label: "Same-day requests", mark: "Hand off to staff" },
    ],
  },
  insuranceList: {
    title: "Insurance list",
    meta: "Maintained by staff",
    rows: [
      { label: "Aetna PPO", mark: "Accepted" },
      { label: "Blue Cross Blue Shield", mark: "Accepted" },
      { label: "UnitedHealthcare", mark: "Accepted" },
      { label: "Medicaid HMO", mark: "Not accepted", flag: true },
    ],
  },
  knowledgeBase: {
    title: "Knowledge base",
    meta: "History",
    rows: [
      { label: "Parking and directions", detail: "Edited by Maria R. · Mar 2" },
      { label: "Holiday hours", detail: "Edited by Dana L. · Feb 27" },
      { label: "What to bring to your visit", detail: "Edited by Maria R. · Feb 20" },
    ],
  },
  scenarios: {
    title: "Simulation run",
    meta: "LiveKit Simulations",
    rows: [
      { label: "Out-of-network provider requested", mark: "Passed" },
      { label: "Patient reschedules twice", mark: "Passed" },
      { label: "Caller mentions an urgent symptom", mark: "Escalated" },
      { label: "Caller asks for a provider by name", mark: "Passed" },
    ],
  },
  taskInbox: {
    title: "Task inbox",
    meta: "3 open",
    rows: [
      { label: "Refill question", detail: "From a call · 8:14 AM", mark: "New", flag: true },
      { label: "Reschedule request", detail: "From a text · 8:02 AM", mark: "New", flag: true },
      { label: "Billing question", detail: "From a call · Yesterday", mark: "Assigned" },
    ],
  },
  textThread: {
    title: "Text",
    meta: "Dana L. · Front desk",
    thread: [
      { who: "Front desk", text: "Hi Ms. Brooks, a 2:30 opened up tomorrow. Would you like it?", side: "right" },
      { who: "Patient", text: "Yes please!", side: "left" },
      { who: "Front desk", text: "You're booked. See you tomorrow at 2:30.", side: "right" },
    ],
  },
  callHistory: {
    title: "Call history",
    meta: "Today",
    rows: [
      { label: "Booked a new patient", detail: "9:12 AM · 4 min", mark: "Transcript" },
      { label: "Answered an hours question", detail: "9:05 AM · 1 min", mark: "Transcript" },
      { label: "Handed off a billing question", detail: "8:51 AM · 3 min", mark: "Transcript" },
    ],
  },
  connected: {
    title: "Maria's Teammate",
    meta: "Access",
    rows: [
      { label: "AdvancedMD", detail: "Schedule and patients", mark: "Connected" },
      { label: "Acuity workspace", detail: "Tasks and calls", mark: "Connected" },
      { label: "Commitments to patients", detail: "Wait for Maria's sign-off", mark: "Sign-off", flag: true },
    ],
  },
  goal: {
    title: "Goal",
    meta: "Work March recall list",
    rows: [
      { label: "Find patients due in March", mark: "Done" },
      { label: "Call and text each patient", mark: "In progress", flag: true },
      { label: "Book them in AdvancedMD", mark: "Next" },
      { label: "Report back to Maria", mark: "Friday" },
    ],
  },
  briefing: {
    title: "#front-desk",
    meta: "Slack",
    thread: [
      { who: "Maria R.", text: "Can you confirm tomorrow's surgery patients?", side: "left" },
      { who: "Teammate", text: "Done. One patient still needs a ride, so I flagged it for you to approve.", side: "right" },
    ],
  },
  recallList: {
    title: "Recall list",
    meta: "March",
    rows: [
      { label: "J. Alvarez", mark: "Booked Mar 12" },
      { label: "K. Nguyen", mark: "Texted, waiting" },
      { label: "P. Brooks", mark: "Left voicemail" },
      { label: "S. Haddad", mark: "Booked Mar 15" },
    ],
  },
  closeLoop: {
    title: "Tasks",
    meta: "Picked up by Teammate",
    rows: [
      { label: "Refill question", detail: "Pharmacy called back", mark: "Resolved" },
      { label: "Reschedule request", detail: "Moved to Thursday", mark: "Resolved" },
      { label: "Records request", detail: "Form sent to patient", mark: "Waiting", flag: true },
    ],
  },
  coverage: {
    title: "Eligibility check",
    meta: "Tomorrow",
    rows: [
      { label: "8:00 · R. Chen", mark: "Active" },
      { label: "8:40 · L. Ortiz", mark: "Active" },
      { label: "9:20 · D. Moore", mark: "Needs a person", flag: true },
      { label: "10:00 · A. Singh", mark: "Active" },
    ],
  },
  hubBooking: {
    title: "Appointment",
    meta: "AdvancedMD",
    rows: [
      { label: "Booked by", mark: "Acuity Agent · 7:42 PM" },
      { label: "Column", mark: "Dr. Patel · Main Street" },
      { label: "Type", mark: "New patient · 40 min" },
      { label: "Appointment ID", mark: "4471902" },
    ],
  },
  hubListing: {
    title: "SynapSYS Marketplace",
    meta: "Listed",
    rows: [
      { label: "Acuity Health", detail: "AI receptionist", mark: "Partner app" },
      { label: "Inbound calls" },
      { label: "Outbound calls" },
      { label: "Insurance eligibility checks" },
    ],
  },
  hubSimulation: {
    title: "Release check",
    meta: "LiveKit Simulations",
    rows: [
      { label: "Caller interrupts mid-sentence", mark: "Passed" },
      { label: "Caller goes quiet after a question", mark: "Passed" },
      { label: "Caller asks for a person", mark: "Transferred" },
      { label: "Caller gives the wrong date of birth", mark: "Passed" },
    ],
  },
  amdListing: {
    title: "AdvancedMD Marketplace",
    meta: "Acuity Health",
    rows: [
      { label: "Patient calls answered 24/7", mark: "Listed" },
      { label: "Scheduling in AdvancedMD", mark: "Listed" },
      { label: "Two-way texting", mark: "Listed" },
      { label: "Staff tasks with context", mark: "Listed" },
    ],
  },
  amdColumns: {
    title: "Scheduler setup",
    meta: "Read from AdvancedMD",
    rows: [
      { label: "Dr. Patel", detail: "Main Street · Mon–Fri", mark: "8:00–5:00 · 20 min" },
      { label: "Dr. Kim", detail: "Main Street · Mon–Thu", mark: "7:30–4:00 · 15 min" },
      { label: "Dr. Alvarez", detail: "Lakeside · Tue, Thu", mark: "9:00–3:00 · 20 min" },
    ],
  },
  amdAppointmentTypes: {
    title: "Appointment types",
    meta: "Main Street",
    rows: [
      { label: "New patient, adult", mark: "NP Comprehensive" },
      { label: "New patient, pediatric", mark: "NP Pediatric" },
      { label: "Established patient", mark: "EP Follow-up" },
      { label: "After surgery", mark: "Post-op check" },
    ],
  },
  amdOpenings: {
    title: "Dr. Patel · Tuesday",
    meta: "Live schedule",
    rows: [
      { label: "9:00 AM", mark: "Booked" },
      { label: "9:20 AM", mark: "Open", flag: true },
      { label: "9:40 AM", mark: "Block hold" },
      { label: "10:00 AM", mark: "Open", flag: true },
    ],
  },
  amdPatient: {
    title: "Patient lookup",
    meta: "AdvancedMD",
    rows: [
      { label: "J. Alvarez", detail: "Matched by name and date of birth", mark: "Found" },
      { label: "Last visit", mark: "March 2026" },
      { label: "Carrier on file", mark: "Aetna · accepted" },
    ],
  },
} satisfies Record<string, Vignette>
