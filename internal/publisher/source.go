package publisher

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"
)

// Source concentra el acceso a las fuentes upstream. Las URLs son campos para poder
// sustituirlas por un httptest.Server en los tests sin tocar la lógica.
type Source struct {
	Client *http.Client
	Token  string
	URLs   struct {
		GitHub     string
		PHPNet     string
		WindowsPHP string
		EOL        string
		Postgres   string
		MariaDB    string
		MongoDB    string
		Node       string
		OSGeo      string
		PostGIS    string
	}
}

func NewSource(token string) *Source {
	s := &Source{Client: &http.Client{Timeout: 5 * time.Minute}, Token: token}
	s.URLs.GitHub = envOr("DEVENV_PUBLISH_GITHUB_API", "https://api.github.com")
	s.URLs.PHPNet = envOr("DEVENV_PUBLISH_PHP_NET", "https://www.php.net")
	s.URLs.WindowsPHP = envOr("DEVENV_PUBLISH_WINDOWS_PHP", "https://downloads.php.net/~windows")
	s.URLs.EOL = envOr("DEVENV_PUBLISH_EOL", "https://endoflife.date/api")
	s.URLs.Postgres = envOr("DEVENV_PUBLISH_POSTGRES", "https://www.postgresql.org")
	s.URLs.MariaDB = envOr("DEVENV_PUBLISH_MARIADB", "https://downloads.mariadb.org")
	s.URLs.MongoDB = envOr("DEVENV_PUBLISH_MONGODB", "https://downloads.mongodb.org")
	s.URLs.Node = envOr("DEVENV_PUBLISH_NODE", "https://nodejs.org/dist")
	s.URLs.OSGeo = envOr("DEVENV_PUBLISH_OSGEO", "https://download.osgeo.org/postgis/windows")
	s.URLs.PostGIS = envOr("DEVENV_PUBLISH_POSTGIS", "https://download.osgeo.org/postgis/source/")
	return s
}

func envOr(name, def string) string {
	if v := os.Getenv(name); v != "" {
		return v
	}
	return def
}

func (s *Source) client() *http.Client {
	if s.Client != nil {
		return s.Client
	}
	return http.DefaultClient
}

func (s *Source) Do(req *http.Request) (*http.Response, error) {
	if s.Token != "" && strings.HasPrefix(req.URL.String(), s.URLs.GitHub+"/") {
		req.Header.Set("Authorization", "Bearer "+s.Token)
	}
	return s.client().Do(req)
}

func (s *Source) JSON(url string, v any) error {
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "application/json")
	resp, err := s.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		b, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return fmt.Errorf("GET %s: %s: %s", url, resp.Status, b)
	}
	return json.NewDecoder(resp.Body).Decode(v)
}

func (s *Source) Text(url string) (string, error) {
	resp, err := s.client().Get(url)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("GET %s: %s", url, resp.Status)
	}
	b, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	return string(b), err
}

func (s *Source) Open(url string) (io.ReadCloser, error) {
	resp, err := s.client().Get(url)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		resp.Body.Close()
		return nil, fmt.Errorf("GET %s: %s", url, resp.Status)
	}
	return resp.Body, nil
}

func (s *Source) Head(url string) (*http.Response, error) {
	req, err := http.NewRequest("HEAD", url, nil)
	if err != nil {
		return nil, err
	}
	return s.Do(req)
}

func (s *Source) Range(url string, off, n int64) ([]byte, error) {
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Range", fmt.Sprintf("bytes=%d-%d", off, off+n-1))
	resp, err := s.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusPartialContent {
		return nil, fmt.Errorf("GET %s (range): %s", url, resp.Status)
	}
	b, err := io.ReadAll(io.LimitReader(resp.Body, n))
	if err != nil {
		return nil, err
	}
	if int64(len(b)) != n {
		return nil, io.ErrUnexpectedEOF
	}
	return b, nil
}
