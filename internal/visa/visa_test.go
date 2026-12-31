package visa

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

const usCSV = `"Fiscal Year",Employer,"Initial Approval","Initial Denial","Continuing Approval","Continuing Denial",NAICS,"Tax ID",State,City,ZIP
2023,"GOOGLE LLC",120,3,800,5,54,3581,CA,"MOUNTAIN VIEW",94043
2023,"GOOGLE LLC",10,0,40,1,54,9581,CA,"MOUNTAIN VIEW",94043
2023,"META PLATFORMS INC",300,10,900,2,51,1111,CA,"MENLO PARK",94025
2023,"AMAZON.COM SERVICES LLC",2000,50,4000,30,45,2222,WA,SEATTLE,98109
2023,"APPLE INC",500,5,1500,4,33,3333,CA,CUPERTINO,95014
2023,"APPLE BAKERY LLC",0,0,1,0,31,4444,NY,"NEW YORK",10001
`

const ukCSV = "Organisation Name,Town/City,County,Type & Rating,Route\n" +
	"Google (UK) Limited,London,,Worker (A (Premium)),Skilled Worker\n" +
	"Google (UK) Limited,London,,Worker (A (Premium)),Global Business Mobility: Senior or Specialist Worker\n" +
	"Everest Kitchen Ltd T/A Gurkha Swindon,Swindon,Wiltshire,Worker (A rating),Skilled Worker\n" +
	"Monzo Bank Ltd,London,,Worker (A rating),Skilled Worker\n"

func server(t *testing.T) (*httptest.Server, *int32) {
	var hits int32
	mux := http.NewServeMux()
	mux.HandleFunc("/us-2024.csv", func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&hits, 1)
		w.Header().Set("Content-Type", "text/html")
		w.WriteHeader(404)
	})
	mux.HandleFunc("/us-2023.csv", func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&hits, 1)
		w.Header().Set("Content-Type", "text/csv")
		w.Write([]byte(usCSV))
	})
	var srv *httptest.Server
	mux.HandleFunc("/uk-page", func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&hits, 1)
		// the real page links an absolute assets.publishing.service.gov.uk URL; the test swaps the host
		w.Write([]byte(`<a href="https://assets.publishing.service.gov.uk/media/abc/SP_-_Worker_and_Temporary_Worker_Web_Register_-_2026-12-18.csv">CSV</a>`))
	})
	mux.HandleFunc("/media/abc/", func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&hits, 1)
		w.Write([]byte(ukCSV))
	})
	srv = httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv, &hits
}

// rewrite sends assets.publishing.service.gov.uk requests to the test server.
type rewrite struct{ to string }

func (rw rewrite) RoundTrip(r *http.Request) (*http.Response, error) {
	u := *r.URL
	if u.Host == "assets.publishing.service.gov.uk" {
		u.Scheme, u.Host = "http", strings.TrimPrefix(rw.to, "http://")
	}
	r2 := r.Clone(r.Context())
	r2.URL = &u
	r2.Host = u.Host
	return http.DefaultTransport.RoundTrip(r2)
}

func setup(t *testing.T) (*DB, string) {
	srv, _ := server(t)
	dir := filepath.Join(t.TempDir(), ".touchgrass", "visa")
	opt := &Options{
		Client: &http.Client{Transport: rewrite{srv.URL}, Timeout: 10 * time.Second},
		USURLs: []string{srv.URL + "/us-2024.csv", srv.URL + "/us-2023.csv"},
		UKPage: srv.URL + "/uk-page",
		Now:    time.Date(2026, 12, 19, 0, 0, 0, 0, time.UTC),
	}
	got, err := Download(context.Background(), dir, nil, opt)
	if err != nil || len(got) != 2 {
		t.Fatalf("download: %+v %v", got, err)
	}
	db, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	return db, dir
}

func TestDownloadAndLookup(t *testing.T) {
	db, _ := setup(t)
	if len(db.Sources) != 2 {
		t.Fatalf("sources %+v", db.Sources)
	}
	g := db.Lookup("Google")
	if len(g) != 2 {
		t.Fatalf("google: %+v", g)
	}
	us, uk := g[0], g[1]
	if us.Country != US || us.Approvals != 970 || us.Initial != 130 || us.Denials != 9 || !us.Exact {
		t.Fatalf("us: %+v", us)
	}
	if us.Source.Period != "FY2023" || !strings.Contains(us.Source.Label(), "fetched 2026-12-19") {
		t.Fatalf("us source: %+v", us.Source)
	}
	if !strings.Contains(us.Summary, "970 H-1B petitions approved in FY2023 (130 new)") {
		t.Fatalf("summary: %s", us.Summary)
	}
	if uk.Country != UK || len(uk.Routes) != 2 || uk.Source.Period != "register of 2026-12-18" || !strings.Contains(uk.Summary, "Skilled Worker") {
		t.Fatalf("uk: %+v", uk)
	}
	if Signal(g) != "Sponsored visas before: US H-1B, UK sponsor" {
		t.Fatalf("signal: %q", Signal(g))
	}
}

func TestNameMatching(t *testing.T) {
	db, _ := setup(t)
	cases := []struct {
		q     string
		want  string
		exact bool
	}{
		{"Meta", "META PLATFORMS INC", false},
		{"Amazon", "AMAZON.COM SERVICES LLC", false},
		{"Apple", "APPLE INC", true},
		{"Gurkha Swindon", "Everest Kitchen Ltd T/A Gurkha Swindon", true},
		{"Monzo Bank", "Monzo Bank Ltd", true},
	}
	for _, c := range cases {
		ms := db.Lookup(c.q)
		if len(ms) != 1 || ms[0].Name != c.want || ms[0].Exact != c.exact {
			t.Errorf("%s: %+v", c.q, ms)
		}
	}
	// "Apple" must not pull in "Apple Bakery"
	if ms := db.Lookup("Apple"); ms[0].Approvals != 2000 {
		t.Errorf("apple merged with a bakery: %+v", ms)
	}
	if ms := db.Lookup("Monzo"); len(ms) != 0 {
		t.Errorf("monzo bank is not a soft suffix: %+v", ms)
	}
	if ms := db.Lookup("Unknown Startup"); len(ms) != 0 {
		t.Errorf("unknown: %+v", ms)
	}
}

func TestKey(t *testing.T) {
	for in, want := range map[string]string{
		"Google (UK) Limited":           "google",
		"GOOGLE LLC":                    "google",
		"The Walt Disney Company":       "walt disney",
		"AT&T Services, Inc.":           "at and t services",
		"AMAZON.COM SERVICES LLC":       "amazon com services",
		"Tata Consultancy Services Ltd": "tata consultancy services",
	} {
		if got := Key(in); got != want {
			t.Errorf("Key(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestNothingUntilAsked(t *testing.T) {
	_, hits := server(t)
	dir := t.TempDir()
	db, err := Load(dir)
	if err != nil || !db.Empty() || db.Lookup("Google") != nil {
		t.Fatalf("empty load: %v %+v", err, db)
	}
	if *hits != 0 {
		t.Fatal("Load must not download anything")
	}
}

func TestImport(t *testing.T) {
	_, dir := setup(t)
	newer := filepath.Join(t.TempDir(), "export.csv")
	os.WriteFile(newer, []byte("\ufeffEmployer (Petitioner) Name,Initial Approval,Initial Denial,Continuing Approval,Continuing Denial\nSTRIPE INC,40,1,60,0\n"), 0o600)
	s, err := Import(dir, "us", newer, "FY2025")
	if err != nil || s.Period != "FY2025" {
		t.Fatalf("import: %+v %v", s, err)
	}
	db, _ := Load(dir)
	ms := db.Lookup("Stripe")
	if len(ms) != 1 || ms[0].Approvals != 100 || ms[0].Source.Period != "FY2025" {
		t.Fatalf("stripe: %+v", ms)
	}
	if len(db.Lookup("Google")) != 2 {
		t.Fatal("import must not drop the downloaded data")
	}
	bad := filepath.Join(t.TempDir(), "bad.csv")
	os.WriteFile(bad, []byte("a,b\n1,2\n"), 0o600)
	if _, err := Import(dir, "US", bad, ""); err == nil {
		t.Fatal("want an error for a non-sponsor CSV")
	}
}

func TestDownloadErrors(t *testing.T) {
	srv, _ := server(t)
	opt := &Options{Client: srv.Client(), USURLs: []string{srv.URL + "/us-2024.csv"}, UKPage: srv.URL + "/missing"}
	got, err := Download(context.Background(), t.TempDir(), nil, opt)
	if err == nil || len(got) != 0 {
		t.Fatalf("want errors: %+v %v", got, err)
	}
	if _, err := Download(context.Background(), t.TempDir(), []string{"CA"}, opt); err == nil || !strings.Contains(err.Error(), "US and UK") {
		t.Fatalf("unknown country: %v", err)
	}
}
