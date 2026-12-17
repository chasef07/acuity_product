package testdb

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/chasef07/acuity_product/backend/internal/migrations"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Role string

const (
	Portal   Role = "acuity_portal"
	Provider Role = "acuity_provider"
	Realtime Role = "acuity_realtime"
	Worker   Role = "acuity_worker"
)

type DB struct {
	Owner *pgxpool.Pool
	t     *testing.T
	pools map[Role]*pgxpool.Pool
}

func Open(t *testing.T) *DB {
	t.Helper()
	return &DB{Owner: open(t, ""), t: t, pools: map[Role]*pgxpool.Pool{}}
}

func (db *DB) As(role Role) *pgxpool.Pool {
	db.t.Helper()
	if pool, ok := db.pools[role]; ok {
		return pool
	}
	config := db.Owner.Config()
	config.ConnConfig.RuntimeParams["role"] = string(role)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	pool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		db.t.Fatalf("open %s pool: %v", role, err)
	}
	db.t.Cleanup(pool.Close)
	if err := pool.Ping(ctx); err != nil {
		db.t.Fatalf("connect as %s: %v", role, err)
	}
	db.pools[role] = pool
	return pool
}

func DrainNotifications(t *testing.T, listener *pgx.Conn, channel string) []*pgconn.Notification {
	t.Helper()
	const marker = "testdb-drained"
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if _, err := listener.Exec(ctx, `SELECT pg_notify($1, $2)`, channel, marker); err != nil {
		t.Fatalf("mark the end of %s notifications: %v", channel, err)
	}
	var notifications []*pgconn.Notification
	for {
		notification, err := listener.WaitForNotification(ctx)
		if err != nil {
			t.Fatalf("wait for %s notification: %v", channel, err)
		}
		if notification.Payload == marker {
			return notifications
		}
		notifications = append(notifications, notification)
	}
}

func OpenThrough(t *testing.T, last string) *pgxpool.Pool {
	t.Helper()
	return open(t, last)
}

func OpenAsOwner(t *testing.T) *pgxpool.Pool {
	t.Helper()
	return Open(t).Owner
}

func URL(t *testing.T) string {
	t.Helper()
	server := serverURL(t)
	name := packageDatabase(t, server)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	admin := connect(t, ctx, server.String())
	defer func() { _ = admin.Close(context.Background()) }()
	_, err := admin.Exec(ctx, "CREATE DATABASE "+quote(name))
	var pgErr *pgconn.PgError
	if err != nil && !(errors.As(err, &pgErr) && pgErr.Code == "42P04") {
		t.Fatalf("create test database %s: %v", name, err)
	}
	return databaseURL(server, name)
}

func serverURL(t *testing.T) *url.URL {
	t.Helper()
	value := os.Getenv("TEST_DATABASE_URL")
	if value == "" {
		t.Skip("TEST_DATABASE_URL is not set")
	}
	parsed, err := url.Parse(value)
	if err != nil {
		t.Fatalf("parse TEST_DATABASE_URL: %v", err)
	}
	if !strings.HasSuffix(parsed.Path, "_test") {
		t.Fatalf("refusing to reset non-test database %q", parsed.Path)
	}
	return parsed
}

func databaseURL(server *url.URL, name string) string {
	named := *server
	named.Path = "/" + name
	return named.String()
}

func databaseName(t *testing.T, server *url.URL, suffix string) string {
	t.Helper()
	name := strings.TrimSuffix(strings.TrimPrefix(server.Path, "/"), "_test") + "_" + suffix + "_test"
	if len(name) > 63 {
		t.Fatalf("test database name %q exceeds 63 bytes", name)
	}
	return name
}

func packageDatabase(t *testing.T, server *url.URL) string {
	t.Helper()
	directory, err := os.Getwd()
	if err != nil {
		t.Fatalf("find test package: %v", err)
	}
	relative, err := filepath.Rel(repositoryRoot(t), directory)
	if err != nil {
		t.Fatalf("locate test package: %v", err)
	}
	return databaseName(t, server, strings.NewReplacer("/", "_", "-", "_", ".", "_").Replace(relative))
}

func repositoryRoot(t *testing.T) string {
	t.Helper()
	directory, err := os.Getwd()
	if err != nil {
		t.Fatalf("find test package: %v", err)
	}
	root := directory
	for {
		if _, err := os.Stat(filepath.Join(root, "go.mod")); err == nil {
			return root
		}
		parent := filepath.Dir(root)
		if parent == root {
			t.Fatalf("no go.mod above %s", directory)
		}
		root = parent
	}
}

func quote(name string) string {
	return pgx.Identifier{name}.Sanitize()
}

func connect(t *testing.T, ctx context.Context, target string) *pgx.Conn {
	t.Helper()
	connection, err := pgx.Connect(ctx, target)
	if err != nil {
		t.Fatalf("connect to test database server: %v", err)
	}
	return connection
}

func lockName(t *testing.T, ctx context.Context, admin *pgx.Conn, name string) {
	t.Helper()
	if _, err := admin.Exec(ctx, `SELECT pg_advisory_lock(4524, hashtext($1))`, name); err != nil {
		t.Fatalf("lock test database %s: %v", name, err)
	}
}

func open(t *testing.T, last string) *pgxpool.Pool {
	t.Helper()
	server := serverURL(t)
	name := packageDatabase(t, server)
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	admin := connect(t, ctx, server.String())
	t.Cleanup(func() { _ = admin.Close(context.Background()) })
	lockName(t, ctx, admin, name)

	template := "template1"
	if last == "" {
		template = migratedTemplate(t, ctx, server, admin)
	} else {
		createRoles(t, ctx, admin)
	}
	recreate(t, ctx, admin, name, template)

	config, err := pgxpool.ParseConfig(databaseURL(server, name))
	if err != nil {
		t.Fatalf("parse pool config: %v", err)
	}
	config.MaxConns = 4
	config.MinConns = 0
	config.MaxConnIdleTime = time.Minute
	config.MaxConnLifetime = 5 * time.Minute
	config.ConnConfig.OnNotice = func(_ *pgconn.PgConn, notice *pgconn.Notice) {
		if strings.HasPrefix(notice.Message, "HC00") {
			t.Errorf("illegal Call transition: %s", notice.Message)
		}
	}
	pool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		t.Fatalf("open test database: %v", err)
	}
	t.Cleanup(pool.Close)
	if last != "" {
		if err := migrations.ApplyThrough(ctx, pool, last); err != nil {
			t.Fatalf("apply migrations: %v", err)
		}
	}
	return pool
}

func recreate(t *testing.T, ctx context.Context, admin *pgx.Conn, name, template string) {
	t.Helper()
	if _, err := admin.Exec(ctx, "DROP DATABASE IF EXISTS "+quote(name)+" WITH (FORCE)"); err != nil {
		t.Fatalf("drop test database %s: %v", name, err)
	}
	if _, err := admin.Exec(ctx, "CREATE DATABASE "+quote(name)+" TEMPLATE "+quote(template)); err != nil {
		t.Fatalf("create test database %s: %v", name, err)
	}
}

func migratedTemplate(t *testing.T, ctx context.Context, server *url.URL, admin *pgx.Conn) string {
	t.Helper()
	template := databaseName(t, server, "template_"+migrationsDigest(t))
	lockName(t, ctx, admin, template)
	defer func() {
		_, _ = admin.Exec(context.Background(), `SELECT pg_advisory_unlock(4524, hashtext($1))`, template)
	}()
	var ready bool
	if err := admin.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM pg_database WHERE datname = $1)`, template).Scan(&ready); err != nil {
		t.Fatalf("find migrated template: %v", err)
	}
	if ready {
		return template
	}

	createRoles(t, ctx, admin)
	building := strings.TrimSuffix(template, "_test") + "_new_test"
	recreate(t, ctx, admin, building, "template1")
	pool, err := pgxpool.New(ctx, databaseURL(server, building))
	if err != nil {
		t.Fatalf("open migrated template: %v", err)
	}
	err = migrations.Apply(ctx, pool)
	if err == nil {
		err = migrations.ApplyRuntimeGrants(ctx, pool)
	}
	pool.Close()
	if err != nil {
		t.Fatalf("migrate template: %v", err)
	}
	if _, err := admin.Exec(ctx, "ALTER DATABASE "+quote(building)+" RENAME TO "+quote(template)); err != nil {
		t.Fatalf("publish migrated template: %v", err)
	}
	return template
}

func migrationsDigest(t *testing.T) string {
	t.Helper()
	directory := filepath.Join(repositoryRoot(t), "backend", "internal", "migrations")
	files, err := filepath.Glob(filepath.Join(directory, "sql", "*.sql"))
	if err != nil || len(files) == 0 {
		t.Fatalf("list migrations in %s: %v", directory, err)
	}
	digest := sha256.New()
	for _, file := range append(files, filepath.Join(directory, "database-grants.sql")) {
		content, err := os.ReadFile(file)
		if err != nil {
			t.Fatalf("read migration: %v", err)
		}
		_, _ = fmt.Fprintf(digest, "%s %d\n%s", filepath.Base(file), len(content), content)
	}
	return hex.EncodeToString(digest.Sum(nil))[:12]
}

func createRoles(t *testing.T, ctx context.Context, admin *pgx.Conn) {
	t.Helper()
	if _, err := admin.Exec(ctx, `
		DO $roles$
		DECLARE
			role_name text;
		BEGIN
			FOREACH role_name IN ARRAY ARRAY[
				'acuity_auth',
				'acuity_migrate',
				'acuity_portal',
				'acuity_provider',
				'acuity_realtime',
				'acuity_worker'
			] LOOP
				IF NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = role_name) THEN
					BEGIN
						EXECUTE format('CREATE ROLE %I NOLOGIN', role_name);
					EXCEPTION WHEN duplicate_object OR unique_violation THEN
						NULL;
					END;
				END IF;
			END LOOP;
		END
		$roles$
	`); err != nil {
		t.Fatalf("create runtime database roles: %v", err)
	}
}
