package integration

import (
	"context"
	"io"
	"log/slog"
	"testing"
	"time"

	"eldercare-coordination/internal/repository"
	"eldercare-coordination/internal/service"
	"eldercare-coordination/internal/worker"
)

func TestAssignmentWorkerLeavesEndedAssignmentsPlanned(t *testing.T) {
	pool, ctx := openDatabase(t)
	defer pool.Close()
	staff := insertStaffMember(t, ctx, pool, "caregiver")
	now := time.Now().UTC()
	svc := service.New(repository.NewPostgres(pool))
	plan, err := svc.CreatePlan(ctx, service.RequestMeta{RequestID: "assignment"}, service.CreatePlanRequest{Code: "ENDED-PLAN", Name: "Ended", Timezone: "UTC", StartsAt: now.Add(-2 * time.Hour), EndsAt: now.Add(time.Hour), CreatedBy: staff, Residents: []repository.ResidentInput{{Code: "ENDED-SITE", RoomLabel: "A", RequiredTasks: 1}}})
	if err != nil {
		t.Fatal(err)
	}
	assignment := repository.NewAssignment(plan.Plan.ID, plan.ResidentIDs[0], staff, now.Add(-2*time.Hour), now.Add(-time.Hour))
	if err := repository.NewPostgres(pool).CreateAssignment(ctx, assignment); err != nil {
		t.Fatal(err)
	}
	runCtx, cancel := context.WithCancel(context.Background())
	go func() { time.Sleep(50 * time.Millisecond); cancel() }()
	_ = worker.NewAssignmentWorker(repository.NewPostgres(pool), time.Hour, slog.New(slog.NewTextHandler(io.Discard, nil)), nil).Run(runCtx)
	var status string
	if err := pool.QueryRow(ctx, "SELECT status FROM assignments WHERE id=$1", assignment.ID).Scan(&status); err != nil {
		t.Fatal(err)
	}
	if status != "planned" {
		t.Fatalf("status=%s", status)
	}
}
