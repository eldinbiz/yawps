package nodejs

import (
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"

	"yawps/pkg/platform"
)

func newTestEngine(t *testing.T) *Engine {
	t.Helper()
	env := platform.NewEnvManager(platform.NewMemoryEnvStore())
	return NewEngine(platform.NewPaths(t.TempDir()), env, platform.NewDefaultJunctionOps())
}

func TestEngineCommandRunnerSeam(t *testing.T) {
	eng := newTestEngine(t)
	var gotName string
	var gotArgs []string
	eng.SetCommandRunnerForTesting(func(name string, args ...string) (string, string, error) {
		gotName = name
		gotArgs = append([]string(nil), args...)
		return "v24.11.1\n", "", nil
	})

	stdout, stderr, err := eng.runCommand("node.exe", "--version")
	if err != nil || stderr != "" || stdout != "v24.11.1\n" {
		t.Fatalf("unexpected runner result: stdout=%q stderr=%q err=%v", stdout, stderr, err)
	}
	if gotName != "node.exe" || !reflect.DeepEqual(gotArgs, []string{"--version"}) {
		t.Fatalf("runner received name=%q args=%#v", gotName, gotArgs)
	}
}

func TestEngineHTTPClientSeam(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, "catalog")
	}))
	defer srv.Close()

	eng := newTestEngine(t)
	client := srv.Client()
	eng.SetHTTPClientsForTesting(client, client)
	if eng.httpClient != client || eng.downloadClient != client {
		t.Fatal("expected both HTTP clients to use the test client")
	}

	resp, err := eng.httpClient.Get(srv.URL)
	if err != nil {
		t.Fatalf("catalog client request failed: %v", err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil || string(body) != "catalog" {
		t.Fatalf("unexpected catalog response body=%q err=%v", body, err)
	}

	resp, err = eng.downloadClient.Get(srv.URL)
	if err != nil {
		t.Fatalf("download client request failed: %v", err)
	}
	resp.Body.Close()

	eng.SetEndpointsForTesting("http://catalog", "http://primary", "http://fallback", nil)
	if eng.releasesURL != "http://catalog" || eng.baseDownloadURL != "http://primary" || eng.fallbackDownloadURL != "http://fallback" {
		t.Fatalf("endpoint seam not applied: %+v", eng)
	}
}

func TestEngineEnvironmentAndHomeSeams(t *testing.T) {
	eng := newTestEngine(t)
	eng.SetLookupEnvForTesting(func(key string) (string, bool) {
		if key == "NPM_CONFIG_PREFIX" {
			return "C:\\npm-prefix", true
		}
		return "", false
	})
	if got, ok := eng.lookupEnv("NPM_CONFIG_PREFIX"); !ok || got != "C:\\npm-prefix" {
		t.Fatalf("environment seam returned %q, %v", got, ok)
	}

	eng.SetUserHomeDirForTesting(func() (string, error) {
		return "C:\\Users\\tester", nil
	})
	home, err := eng.userHomeDir()
	if err != nil || home != "C:\\Users\\tester" {
		t.Fatalf("home seam returned %q, %v", home, err)
	}

	eng.SetUserHomeDirForTesting(func() (string, error) {
		return "", errors.New("no home")
	})
	if _, err := eng.userHomeDir(); err == nil {
		t.Fatal("expected fake home error")
	}
}
