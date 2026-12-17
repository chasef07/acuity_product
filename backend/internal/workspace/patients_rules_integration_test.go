package workspace_test

import (
	"errors"
	"slices"
	"testing"

	"github.com/chasef07/acuity_product/backend/internal/access"
	"github.com/chasef07/acuity_product/backend/internal/work"
	"github.com/chasef07/acuity_product/backend/internal/workspace"
)

func TestPatientWorkSearchMatchesTheDisplayedNameWithinScope(t *testing.T) {
	f := newPatientWorkFixture(t)
	reader := f.activate("reader")
	owner := f.activate("owner")
	f.own("north", "owner", "insurance")
	const (
		textOnly   = "+17275550701"
		mixed      = "+17275550702"
		colleagues = "+17275550703"
	)
	f.open(patientTask{origin: work.TaskOriginInboundMessageReview, office: "north", phone: textOnly, threadName: "Marisol Vega"})
	f.open(patientTask{origin: work.TaskOriginAbitaAI, office: "north", phone: mixed, category: "insurance", title: "Crown estimate", callerName: "Tobias Lund"})
	f.open(patientTask{origin: work.TaskOriginInboundMessageReview, office: "north", phone: mixed})
	f.open(patientTask{origin: work.TaskOriginAbitaAI, office: "north", phone: colleagues, category: "insurance", title: "Crown estimate", callerName: "Petra Novak"})

	for _, test := range []struct {
		label    string
		identity access.Identity
		scope    workspace.PatientWorkScope
		search   string
		want     []string
	}{
		{"a name known only from the text thread", reader, workspace.PatientWorkMine, "marisol", []string{textOnly}},
		{"the same name under Everyone", reader, workspace.PatientWorkEveryone, "Marisol Vega", []string{textOnly}},
		{"a title only in a colleague's Task", reader, workspace.PatientWorkMine, "crown", nil},
		{"the same title for its owner", owner, workspace.PatientWorkMine, "crown", []string{mixed, colleagues}},
		{"the same title under Everyone", reader, workspace.PatientWorkEveryone, "crown", []string{mixed, colleagues}},
		{"the name the row shows", reader, workspace.PatientWorkMine, "tobias", []string{mixed}},
		{"a name on a patient with nothing in scope", reader, workspace.PatientWorkMine, "petra", nil},
		{"the phone of a patient with nothing in scope", reader, workspace.PatientWorkMine, "555-0703", nil},
	} {
		page := f.query(workspace.QueryPatientWorkCommand{Identity: test.identity, Scope: test.scope, Search: test.search})
		assertPatients(t, test.label, page, test.want...)
		if page.Counts.All != len(test.want) {
			t.Fatalf("%s: All count = %d, want %d", test.label, page.Counts.All, len(test.want))
		}
	}
	if row := patientRow(t, f.query(workspace.QueryPatientWorkCommand{Identity: reader, Search: "marisol"}), textOnly); row.DisplayName != "Marisol Vega" {
		t.Fatalf("text-only patient name = %q, want the thread's name", row.DisplayName)
	}
}

func TestPatientWorkGroupsLimitFollowUpsAndKeepReviews(t *testing.T) {
	f := newPatientWorkFixture(t)
	reader := f.activate("reader")
	const (
		preOp     = "+17275550701"
		insurance = "+17275550702"
		texted    = "+17275550703"
		voicemail = "+17275550704"
		mixed     = "+17275550705"
	)
	ai := func(phone, category string) {
		f.open(patientTask{origin: work.TaskOriginAbitaAI, office: "north", phone: phone, category: category})
	}
	ai(preOp, "pre_op")
	ai(insurance, "insurance")
	f.open(patientTask{origin: work.TaskOriginInboundMessageReview, office: "north", phone: texted})
	f.open(patientTask{origin: work.TaskOriginVoicemail, office: "north", phone: voicemail, voicemail: 9000})
	ai(mixed, "insurance")
	ai(mixed, "pre_op")

	page := f.query(workspace.QueryPatientWorkCommand{
		Identity: reader, Scope: workspace.PatientWorkEveryone,
		Groups: []work.TaskCategory{work.TaskCategoryPreOp},
	})
	assertPatients(t, "Pre-op group", page, preOp, texted, voicemail, mixed)
	if page.Counts.All != 4 || page.Totals.Patients != 4 || page.Totals.OpenTasks != 4 {
		t.Fatalf("Pre-op counts and totals = %+v %+v, want the insurance Tasks left out", page.Counts, page.Totals)
	}
	first := f.query(workspace.QueryPatientWorkCommand{
		Identity: reader, Scope: workspace.PatientWorkEveryone, Limit: 1,
		Groups: []work.TaskCategory{work.TaskCategoryPreOp},
	})
	if _, err := f.reads.QueryPatientWork(f.ctx, workspace.QueryPatientWorkCommand{
		Identity: reader, PracticeID: f.practiceID, Scope: workspace.PatientWorkEveryone, Limit: 1, Cursor: first.NextCursor,
	}); !errors.Is(err, workspace.ErrInvalidInput) {
		t.Fatalf("cursor reused with other groups = %v, want invalid input", err)
	}
	mine := f.query(workspace.QueryPatientWorkCommand{
		Identity: reader, Groups: []work.TaskCategory{work.TaskCategoryPreOp},
	})
	if mine.Totals.PatientsOutsideScope != 0 {
		t.Fatalf("Mine outside scope = %d, want patients outside the chosen groups not offered under Everyone", mine.Totals.PatientsOutsideScope)
	}
	if _, err := f.reads.QueryPatientWork(f.ctx, workspace.QueryPatientWorkCommand{
		Identity: reader, PracticeID: f.practiceID, Groups: []work.TaskCategory{"surgery'); DROP TABLE work_tasks; --"},
	}); !errors.Is(err, workspace.ErrInvalidInput) {
		t.Fatalf("unknown group = %v, want invalid input", err)
	}
}

func TestPatientWorkRoutedTextReviewIsMineOnlyForItsStaffMember(t *testing.T) {
	f := newPatientWorkFixture(t)
	reader := f.activate("reader")
	owner := f.activate("owner")
	const (
		shared        = "+17275550801"
		routed        = "+17275550802"
		outsideOffice = "+17275550803"
	)
	local := f.activate("local")
	f.open(patientTask{origin: work.TaskOriginInboundMessageReview, office: "north", phone: shared})
	route := func(phone, office string, to access.Identity) {
		review := f.open(patientTask{origin: work.TaskOriginInboundMessageReview, office: office, phone: phone})
		if _, err := f.db.Owner.Exec(f.ctx, `UPDATE work_tasks SET routed_to_subject=$2 WHERE id=$1`, review, to.Subject); err != nil {
			t.Fatal(err)
		}
	}
	route(routed, "north", owner)
	route(outsideOffice, "south", local)

	assertPatients(t, "Mine for the staff member who texted", f.query(workspace.QueryPatientWorkCommand{Identity: owner}), shared, routed, outsideOffice)
	readerMine := f.query(workspace.QueryPatientWorkCommand{Identity: reader})
	assertPatients(t, "Mine for everyone else, with a reply routed to someone who cannot see its office shared", readerMine, shared, outsideOffice)
	if readerMine.Totals.PatientsOutsideScope != 1 {
		t.Fatalf("outside scope = %d, want the routed reply offered under Everyone", readerMine.Totals.PatientsOutsideScope)
	}
	assertPatients(t, "Everyone", f.query(workspace.QueryPatientWorkCommand{Identity: reader, Scope: workspace.PatientWorkEveryone}), shared, routed, outsideOffice)
	for identity, want := range map[access.Identity][]string{reader: {shared, outsideOffice}, owner: {shared, routed, outsideOffice}} {
		page, err := f.reads.QueryTasks(f.ctx, workspace.QueryTasksCommand{
			Identity: identity, PracticeID: f.practiceID, Responsibility: "mine", Kind: "texts", Ordering: work.TaskOrderingRecent,
		})
		if err != nil {
			t.Fatal(err)
		}
		got := []string{}
		for _, task := range page.Items {
			got = append(got, task.Phone)
		}
		slices.Sort(got)
		if !slices.Equal(got, want) {
			t.Fatalf("Task query mine for %s = %v, want %v", identity.Email, got, want)
		}
	}
}
