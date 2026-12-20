package services

import (
	"backend/models"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync"
	"testing"

	scryfall "github.com/BlueMonday/go-scryfall"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

type stubSetLister struct {
	sets []scryfall.Set
	err  error
}

func (s *stubSetLister) ListSets(ctx context.Context) ([]scryfall.Set, error) {
	if s.err != nil {
		return nil, s.err
	}
	return s.sets, nil
}

func setupSetDataServiceTest(t *testing.T, lister SetLister) (*SetDataService, *JobService, *SettingsService, *gorm.DB, string) {
	t.Helper()

	// TranslateError: true matches database.NewClient so SQLite unique constraint
	// violations surface as gorm.ErrDuplicatedKey ("duplicated key not allowed").
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{
		TranslateError: true,
	})
	if err != nil {
		t.Fatalf("failed to setup test db: %v", err)
	}

	// Each connection to ":memory:" gets its own empty database, so pin the pool
	// to a single connection to keep every query on the migrated schema.
	sqlDB, err := db.DB()
	if err != nil {
		t.Fatalf("failed to get database instance: %v", err)
	}
	sqlDB.SetMaxOpenConns(1)

	if err := db.AutoMigrate(&models.Job{}, &models.Setting{}, &models.Set{}); err != nil {
		t.Fatalf("failed to migrate: %v", err)
	}

	dataDir := t.TempDir()
	jobService := NewJobService(db)
	settingsService := NewSettingsService(db)
	service := NewSetDataService(db, jobService, lister, dataDir)

	return service, jobService, settingsService, db, dataDir
}

func runSetImport(t *testing.T, service *SetDataService) (*models.Job, error) {
	t.Helper()
	ctx := context.Background()
	job, err := service.jobService.Create(ctx, models.JobTypeSetDataImport, "{}")
	if err != nil {
		t.Fatalf("failed to create job: %v", err)
	}
	scheduler := NewScheduler(nil, nil, service, nil, service.jobService, NewSettingsService(service.db), nil)
	importErr := runJobSync(t, ctx, scheduler, "set_data_update", job.ID, func(ctx context.Context, jobID uint) (any, error) {
		return nil, service.DownloadAndImport(ctx, jobID)
	})
	updatedJob, err := service.jobService.Get(ctx, job.ID)
	if err != nil {
		t.Fatalf("Get failed: %v", err)
	}
	return updatedJob, importErr
}

func TestSetDataService_DownloadAndImport_FreshImport(t *testing.T) {
	iconServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "image/svg+xml")
		_, _ = w.Write([]byte("<svg></svg>"))
	}))
	defer iconServer.Close()

	lister := &stubSetLister{
		sets: []scryfall.Set{
			{ID: "set-1", Code: "lea", Name: "Limited Edition Alpha", SetType: scryfall.SetTypeCore, CardCount: 295, IconSVGURI: iconServer.URL + "/lea.svg"},
			{ID: "set-2", Code: "leb", Name: "Limited Edition Beta", SetType: scryfall.SetTypeCore, CardCount: 302, IconSVGURI: iconServer.URL + "/leb.svg"},
		},
	}

	service, _, settingsService, db, dataDir := setupSetDataServiceTest(t, lister)

	job, err := runSetImport(t, service)
	if err != nil {
		t.Fatalf("DownloadAndImport failed: %v", err)
	}
	if job.Status != models.JobStatusCompleted {
		t.Errorf("job status = %q, want %q", job.Status, models.JobStatusCompleted)
	}

	var sets []models.Set
	if err := db.Order("code ASC").Find(&sets).Error; err != nil {
		t.Fatalf("query sets: %v", err)
	}
	if len(sets) != 2 {
		t.Fatalf("expected 2 sets, got %d", len(sets))
	}
	if sets[0].ScryfallID != "set-1" || sets[0].Code != "lea" || sets[0].IconFilename != "lea.svg" {
		t.Errorf("unexpected first set: %+v", sets[0])
	}
	if _, err := os.Stat(filepath.Join(dataDir, "set-icons", "lea.svg")); err != nil {
		t.Errorf("expected icon file lea.svg to exist: %v", err)
	}

	status, err := settingsService.Get(context.Background(), "set_data_update_last_status")
	if err != nil {
		t.Fatalf("get last status: %v", err)
	}
	if status != "success" {
		t.Errorf("set_data_update_last_status = %q, want %q", status, "success")
	}
}

func TestSetDataService_DownloadAndImport_CodeReassigned(t *testing.T) {
	tests := []struct {
		name     string
		existing []models.Set
		incoming []scryfall.Set
		want     map[string]string // scryfall_id -> code
	}{
		{
			name: "code renamed on existing set and reused by new set listed first",
			existing: []models.Set{
				{ScryfallID: "id-old", Code: "punk", Name: "Black Lotus Unknown Planechase"},
			},
			// Scryfall lists newest sets first, so the new set claiming "punk"
			// arrives before the older set renamed from "punk" to "ounk".
			incoming: []scryfall.Set{
				{ID: "id-new", Code: "punk", Name: "Prismatic Pride"},
				{ID: "id-old", Code: "ounk", Name: "Black Lotus Unknown Planechase"},
			},
			want: map[string]string{
				"id-new": "punk",
				"id-old": "ounk",
			},
		},
		{
			name: "removed set code reused by new set",
			existing: []models.Set{
				{ScryfallID: "id-removed", Code: "om2", Name: "Through the Omenpaths 2"},
			},
			incoming: []scryfall.Set{
				{ID: "id-replacement", Code: "om2", Name: "Through the Omenpaths 2 (New)"},
			},
			want: map[string]string{
				"id-replacement": "om2",
			},
		},
		{
			name: "two existing sets swap codes",
			existing: []models.Set{
				{ScryfallID: "id-a", Code: "aaa", Name: "Set A"},
				{ScryfallID: "id-b", Code: "bbb", Name: "Set B"},
			},
			incoming: []scryfall.Set{
				{ID: "id-a", Code: "bbb", Name: "Set A"},
				{ID: "id-b", Code: "aaa", Name: "Set B"},
			},
			want: map[string]string{
				"id-a": "bbb",
				"id-b": "aaa",
			},
		},
		{
			name: "set removed from Scryfall catalog is pruned",
			existing: []models.Set{
				{ScryfallID: "id-keep", Code: "lea", Name: "Alpha"},
				{ScryfallID: "id-gone", Code: "om2", Name: "Removed Set"},
			},
			incoming: []scryfall.Set{
				{ID: "id-keep", Code: "lea", Name: "Alpha"},
			},
			want: map[string]string{
				"id-keep": "lea",
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			lister := &stubSetLister{sets: tc.incoming}
			service, _, _, db, _ := setupSetDataServiceTest(t, lister)

			if err := db.Create(&tc.existing).Error; err != nil {
				t.Fatalf("seed existing sets: %v", err)
			}

			job, err := runSetImport(t, service)
			if err != nil {
				t.Fatalf("DownloadAndImport failed: %v", err)
			}
			if job.Status != models.JobStatusCompleted {
				t.Errorf("job status = %q, want %q", job.Status, models.JobStatusCompleted)
			}

			var got []models.Set
			if err := db.Find(&got).Error; err != nil {
				t.Fatalf("query sets: %v", err)
			}
			if len(got) != len(tc.want) {
				t.Fatalf("got %d sets (%+v), want %d", len(got), got, len(tc.want))
			}
			for _, s := range got {
				wantCode, ok := tc.want[s.ScryfallID]
				if !ok {
					t.Errorf("unexpected set in db: %+v", s)
					continue
				}
				if s.Code != wantCode {
					t.Errorf("set %s code = %q, want %q", s.ScryfallID, s.Code, wantCode)
				}
			}
		})
	}
}

func TestSetDataService_DownloadAndImport_EmptyCatalogPreservesExistingSets(t *testing.T) {
	lister := &stubSetLister{sets: []scryfall.Set{}}
	service, _, _, db, _ := setupSetDataServiceTest(t, lister)

	seed := models.Set{ScryfallID: "id-keep", Code: "lea", Name: "Alpha"}
	if err := db.Create(&seed).Error; err != nil {
		t.Fatalf("seed set: %v", err)
	}

	if _, err := runSetImport(t, service); err != nil {
		t.Fatalf("DownloadAndImport failed: %v", err)
	}

	var count int64
	if err := db.Model(&models.Set{}).Count(&count).Error; err != nil {
		t.Fatalf("count sets: %v", err)
	}
	if count != 1 {
		t.Errorf("expected existing set to be preserved on empty catalog, got count %d", count)
	}
}

func TestSetDataService_DownloadAndImport_RollsBackOnSaveError(t *testing.T) {
	// Duplicate code inside the incoming catalog itself triggers a unique constraint
	// violation; the transaction must roll back so existing sets are not lost.
	lister := &stubSetLister{
		sets: []scryfall.Set{
			{ID: "id-1", Code: "dup", Name: "First"},
			{ID: "id-2", Code: "dup", Name: "Second"},
		},
	}
	service, _, settingsService, db, _ := setupSetDataServiceTest(t, lister)

	seed := models.Set{ScryfallID: "id-existing", Code: "lea", Name: "Alpha"}
	if err := db.Create(&seed).Error; err != nil {
		t.Fatalf("seed set: %v", err)
	}

	job, err := runSetImport(t, service)
	if !errors.Is(err, gorm.ErrDuplicatedKey) {
		t.Fatalf("expected gorm.ErrDuplicatedKey, got: %v", err)
	}
	if job.Status != models.JobStatusFailed {
		t.Errorf("job status = %q, want %q", job.Status, models.JobStatusFailed)
	}

	var got []models.Set
	if err := db.Find(&got).Error; err != nil {
		t.Fatalf("query sets: %v", err)
	}
	if len(got) != 1 || got[0].ScryfallID != "id-existing" {
		t.Errorf("expected existing set to remain intact after rollback, got %+v", got)
	}

	status, err := settingsService.Get(context.Background(), "set_data_update_last_status")
	if err != nil {
		t.Fatalf("get last status: %v", err)
	}
	if status != "failed" {
		t.Errorf("set_data_update_last_status = %q, want %q", status, "failed")
	}
}

func TestSetDataService_DownloadAndImport_IconCacheInvalidation(t *testing.T) {
	tests := []struct {
		name           string
		existing       []models.Set
		seededIcons    map[string]string // filename -> content
		serverIcons    map[string]string // URL path -> SVG body
		incoming       func(baseURL string) []scryfall.Set
		wantFiles      map[string]string // filename -> expected content
		wantRequests   map[string]int    // URL path -> expected request count
		wantDownloaded int
		wantSkipped    int
	}{
		{
			name: "code reassigned to a new set redownloads icon",
			existing: []models.Set{
				{ScryfallID: "id-old", Code: "punk", Name: "Black Lotus Unknown Planechase", IconFilename: "punk.svg"},
			},
			seededIcons: map[string]string{
				"punk.svg": "<svg>old-punk</svg>",
			},
			serverIcons: map[string]string{
				"/punk.svg": "<svg>new-punk</svg>",
				"/ounk.svg": "<svg>ounk</svg>",
			},
			incoming: func(baseURL string) []scryfall.Set {
				return []scryfall.Set{
					{ID: "id-new", Code: "punk", Name: "Prismatic Pride", IconSVGURI: baseURL + "/punk.svg"},
					{ID: "id-old", Code: "ounk", Name: "Black Lotus Unknown Planechase", IconSVGURI: baseURL + "/ounk.svg"},
				}
			},
			wantFiles: map[string]string{
				"punk.svg": "<svg>new-punk</svg>",
				"ounk.svg": "<svg>ounk</svg>",
			},
			wantRequests: map[string]int{
				"/punk.svg": 1,
				"/ounk.svg": 1,
			},
			wantDownloaded: 2,
			wantSkipped:    0,
		},
		{
			name: "two sets swap codes redownloads both icons",
			existing: []models.Set{
				{ScryfallID: "id-a", Code: "aaa", Name: "Set A", IconFilename: "aaa.svg"},
				{ScryfallID: "id-b", Code: "bbb", Name: "Set B", IconFilename: "bbb.svg"},
			},
			seededIcons: map[string]string{
				"aaa.svg": "<svg>old-a</svg>",
				"bbb.svg": "<svg>old-b</svg>",
			},
			serverIcons: map[string]string{
				"/bbb-for-a.svg": "<svg>new-a</svg>",
				"/aaa-for-b.svg": "<svg>new-b</svg>",
			},
			incoming: func(baseURL string) []scryfall.Set {
				return []scryfall.Set{
					{ID: "id-a", Code: "bbb", Name: "Set A", IconSVGURI: baseURL + "/bbb-for-a.svg"},
					{ID: "id-b", Code: "aaa", Name: "Set B", IconSVGURI: baseURL + "/aaa-for-b.svg"},
				}
			},
			wantFiles: map[string]string{
				"bbb.svg": "<svg>new-a</svg>",
				"aaa.svg": "<svg>new-b</svg>",
			},
			wantRequests: map[string]int{
				"/bbb-for-a.svg": 1,
				"/aaa-for-b.svg": 1,
			},
			wantDownloaded: 2,
			wantSkipped:    0,
		},
		{
			name: "unchanged code uses cached icon without downloading again",
			existing: []models.Set{
				{ScryfallID: "id-1", Code: "lea", Name: "Limited Edition Alpha", IconFilename: "lea.svg"},
			},
			seededIcons: map[string]string{
				"lea.svg": "<svg>cached-lea</svg>",
			},
			serverIcons: map[string]string{
				"/lea.svg": "<svg>fresh-lea</svg>",
			},
			incoming: func(baseURL string) []scryfall.Set {
				return []scryfall.Set{
					{ID: "id-1", Code: "lea", Name: "Limited Edition Alpha", IconSVGURI: baseURL + "/lea.svg"},
				}
			},
			wantFiles: map[string]string{
				"lea.svg": "<svg>cached-lea</svg>",
			},
			wantRequests:   map[string]int{},
			wantDownloaded: 0,
			wantSkipped:    1,
		},
		{
			name: "previously pruned set code reused later redownloads stale icon",
			existing: []models.Set{
				{ScryfallID: "id-keep", Code: "lea", Name: "Limited Edition Alpha", IconFilename: "lea.svg"},
			},
			seededIcons: map[string]string{
				"lea.svg": "<svg>cached-lea</svg>",
				"om2.svg": "<svg>stale-om2</svg>",
			},
			serverIcons: map[string]string{
				"/lea.svg": "<svg>fresh-lea</svg>",
				"/om2.svg": "<svg>new-om2</svg>",
			},
			incoming: func(baseURL string) []scryfall.Set {
				return []scryfall.Set{
					{ID: "id-keep", Code: "lea", Name: "Limited Edition Alpha", IconSVGURI: baseURL + "/lea.svg"},
					{ID: "id-new", Code: "om2", Name: "Through the Omenpaths 2", IconSVGURI: baseURL + "/om2.svg"},
				}
			},
			wantFiles: map[string]string{
				"lea.svg": "<svg>cached-lea</svg>",
				"om2.svg": "<svg>new-om2</svg>",
			},
			wantRequests: map[string]int{
				"/om2.svg": 1,
			},
			wantDownloaded: 1,
			wantSkipped:    1,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var mu sync.Mutex
			requests := make(map[string]int)

			iconServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				mu.Lock()
				requests[r.URL.Path]++
				mu.Unlock()

				body, ok := tc.serverIcons[r.URL.Path]
				if !ok {
					http.NotFound(w, r)
					return
				}
				w.Header().Set("Content-Type", "image/svg+xml")
				_, _ = w.Write([]byte(body))
			}))
			defer iconServer.Close()

			lister := &stubSetLister{sets: tc.incoming(iconServer.URL)}
			service, _, _, db, dataDir := setupSetDataServiceTest(t, lister)

			if err := db.Create(&tc.existing).Error; err != nil {
				t.Fatalf("seed existing sets: %v", err)
			}

			iconDir := filepath.Join(dataDir, "set-icons")
			if err := os.MkdirAll(iconDir, 0755); err != nil {
				t.Fatalf("create icon dir: %v", err)
			}
			for filename, content := range tc.seededIcons {
				if err := os.WriteFile(filepath.Join(iconDir, filename), []byte(content), 0644); err != nil {
					t.Fatalf("seed icon %s: %v", filename, err)
				}
			}

			job, err := runSetImport(t, service)
			if err != nil {
				t.Fatalf("DownloadAndImport failed: %v", err)
			}
			if job.Status != models.JobStatusCompleted {
				t.Errorf("job status = %q, want %q", job.Status, models.JobStatusCompleted)
			}

			var meta SetJobMetadata
			if err := json.Unmarshal([]byte(job.Metadata), &meta); err != nil {
				t.Fatalf("unmarshal job metadata: %v", err)
			}
			if meta.IconsDownloaded != tc.wantDownloaded {
				t.Errorf("IconsDownloaded = %d, want %d", meta.IconsDownloaded, tc.wantDownloaded)
			}
			if meta.IconsSkipped != tc.wantSkipped {
				t.Errorf("IconsSkipped = %d, want %d", meta.IconsSkipped, tc.wantSkipped)
			}

			for filename, wantContent := range tc.wantFiles {
				gotBytes, err := os.ReadFile(filepath.Join(iconDir, filename))
				if err != nil {
					t.Fatalf("read icon %s: %v", filename, err)
				}
				if string(gotBytes) != wantContent {
					t.Errorf("icon %s = %q, want %q", filename, string(gotBytes), wantContent)
				}
			}

			mu.Lock()
			defer mu.Unlock()
			if len(requests) != len(tc.wantRequests) {
				t.Errorf("requests = %v, want %v", requests, tc.wantRequests)
			}
			for path, wantCount := range tc.wantRequests {
				if requests[path] != wantCount {
					t.Errorf("requests[%q] = %d, want %d", path, requests[path], wantCount)
				}
			}
		})
	}
}

func TestSetDataService_DownloadAndImport_ReassignedCodeDownloadFailureRemovesStaleIcon(t *testing.T) {
	var mu sync.Mutex
	failDownload := true

	iconServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		shouldFail := failDownload
		mu.Unlock()

		if shouldFail {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "image/svg+xml")
		_, _ = w.Write([]byte("<svg>new-punk</svg>"))
	}))
	defer iconServer.Close()

	lister := &stubSetLister{
		sets: []scryfall.Set{
			{ID: "id-new", Code: "punk", Name: "Prismatic Pride", IconSVGURI: iconServer.URL + "/punk.svg"},
		},
	}
	service, _, _, db, dataDir := setupSetDataServiceTest(t, lister)

	if err := db.Create(&models.Set{
		ScryfallID:   "id-old",
		Code:         "punk",
		Name:         "Black Lotus Unknown Planechase",
		IconFilename: "punk.svg",
	}).Error; err != nil {
		t.Fatalf("seed existing set: %v", err)
	}

	iconPath := filepath.Join(dataDir, "set-icons", "punk.svg")
	if err := os.MkdirAll(filepath.Dir(iconPath), 0755); err != nil {
		t.Fatalf("create icon dir: %v", err)
	}
	if err := os.WriteFile(iconPath, []byte("<svg>old-punk</svg>"), 0644); err != nil {
		t.Fatalf("seed stale icon: %v", err)
	}

	// First import fails to download the new icon; stale file must be removed
	// so the old set's icon is not served and the next import retries.
	job, err := runSetImport(t, service)
	if err != nil {
		t.Fatalf("first DownloadAndImport failed: %v", err)
	}
	if job.Status != models.JobStatusCompleted {
		t.Errorf("first job status = %q, want %q", job.Status, models.JobStatusCompleted)
	}
	if _, err := os.Stat(iconPath); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("expected stale icon file to be removed on download failure, got err=%v", err)
	}

	var set models.Set
	if err := db.First(&set, "scryfall_id = ?", "id-new").Error; err != nil {
		t.Fatalf("query set after first import: %v", err)
	}
	if set.IconFilename != "" {
		t.Errorf("IconFilename after failed download = %q, want empty", set.IconFilename)
	}

	// Second import succeeds once the icon server recovers.
	mu.Lock()
	failDownload = false
	mu.Unlock()

	if _, err := runSetImport(t, service); err != nil {
		t.Fatalf("second DownloadAndImport failed: %v", err)
	}
	gotBytes, err := os.ReadFile(iconPath)
	if err != nil {
		t.Fatalf("read recovered icon: %v", err)
	}
	if string(gotBytes) != "<svg>new-punk</svg>" {
		t.Errorf("recovered icon = %q, want %q", string(gotBytes), "<svg>new-punk</svg>")
	}
	if err := db.First(&set, "scryfall_id = ?", "id-new").Error; err != nil {
		t.Fatalf("query set after second import: %v", err)
	}
	if set.IconFilename != "punk.svg" {
		t.Errorf("IconFilename after recovery = %q, want %q", set.IconFilename, "punk.svg")
	}
}
