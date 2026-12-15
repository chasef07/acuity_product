package main

import (
	"context"
	"testing"
	"time"

	"github.com/chasef07/acuity_product/backend/internal/testdb"
)

type recordingWakeTarget struct {
	wakes     chan struct{}
	listening chan bool
}

func (target recordingWakeTarget) Wake() { target.wakes <- struct{}{} }

func (target recordingWakeTarget) SetWakeListening(listening bool) { target.listening <- listening }

func TestWorkerWakeListenerReportsEveryEnqueueAndRecoversItsConnection(t *testing.T) {
	db := testdb.Open(t)
	target := recordingWakeTarget{wakes: make(chan struct{}, 16), listening: make(chan bool, 16)}
	ctx, cancel := context.WithCancel(context.Background())
	stopped := make(chan struct{})
	go func() {
		defer close(stopped)
		listenForWorkerWake(ctx, testdb.URL(t), target, 200*time.Millisecond)
	}()
	expectListening := func(want bool, description string) {
		t.Helper()
		select {
		case got := <-target.listening:
			if got != want {
				t.Fatalf("%s: listening = %t, want %t", description, got, want)
			}
		case <-time.After(5 * time.Second):
			t.Fatalf("%s: no listening report", description)
		}
	}
	expectWake := func(description string) {
		t.Helper()
		if _, err := db.As(testdb.Provider).Exec(context.Background(),
			`SELECT pg_notify('acuity_worker_wake', '')`,
		); err != nil {
			t.Fatal(err)
		}
		select {
		case <-target.wakes:
		case <-time.After(5 * time.Second):
			t.Fatalf("%s: enqueue did not wake the worker", description)
		}
	}

	expectListening(true, "first connection")
	expectWake("first connection")
	time.Sleep(500 * time.Millisecond)
	expectWake("after idle connection checks")
	select {
	case got := <-target.listening:
		t.Fatalf("idle connection checks reported listening = %t", got)
	default:
	}

	if _, err := db.Owner.Exec(context.Background(), `
		SELECT pg_terminate_backend(pid)
		FROM pg_stat_activity
		WHERE datname = current_database() AND application_name = $1
	`, workerWakeApplicationName); err != nil {
		t.Fatal(err)
	}
	expectListening(false, "terminated connection")
	expectListening(true, "reconnection")
	expectWake("reconnection")

	cancel()
	expectListening(false, "shutdown")
	select {
	case <-stopped:
	case <-time.After(5 * time.Second):
		t.Fatal("worker wake listener did not stop")
	}
}
