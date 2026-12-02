package publisher

import (
	"encoding/json"
	"fmt"
	"strings"
)

// latestPHP: última release de una minor de PHP, o su RC si la minor aún no salió.
func latestPHP(s *Source, minor string) (string, error) {
	var r struct {
		Version string `json:"version"`
		Error   string `json:"error"`
	}
	url := fmt.Sprintf("%s/releases/index.php?json&version=%s", s.URLs.PHPNet, minor)
	if err := s.JSON(url, &r); err != nil {
		return "", err
	}
	if r.Version == "" && r.Error != "" {
		return latestPHPRC(s, minor)
	}
	if !strings.HasPrefix(r.Version, minor+".") {
		return "", fmt.Errorf("php.net devolvió %q para PHP %s", r.Version, minor)
	}
	return r.Version, nil
}

func phpRCs(s *Source) (map[string]string, error) {
	var r map[string]json.RawMessage
	url := s.URLs.PHPNet + "/pre-release-builds.php?format=json"
	if err := s.JSON(url, &r); err != nil {
		return nil, err
	}
	out := map[string]string{}
	for next, raw := range r {
		var e struct {
			Release struct {
				Version string `json:"version"`
			} `json:"release"`
		}
		if json.Unmarshal(raw, &e) == nil && e.Release.Version != "" {
			out[next] = e.Release.Version
		}
	}
	return out, nil
}

func latestPHPRC(s *Source, minor string) (string, error) {
	rcs, err := phpRCs(s)
	if err != nil {
		return "", err
	}
	if v := rcs[minor+".0"]; newMinorRC.MatchString(v) {
		return v, nil
	}
	return "", fmt.Errorf("php.net no tiene release ni RC de PHP %s", minor)
}

// latestWindowsPHP: última versión de PHP Windows de windows.php.net (o su RC en qa/).
func latestWindowsPHP(s *Source, minors []string) (map[string]string, error) {
	type builds map[string]struct {
		Version string `json:"version"`
	}
	var r, qa builds
	if err := s.JSON(s.URLs.WindowsPHP+"/releases/releases.json", &r); err != nil {
		return nil, err
	}
	out := map[string]string{}
	for _, minor := range minors {
		if e, ok := r[minor]; ok && inLine(e.Version, minor) {
			out[minor] = e.Version
			continue
		}
		if qa == nil {
			if err := s.JSON(s.URLs.WindowsPHP+"/qa/releases.json", &qa); err != nil {
				return out, err
			}
		}
		if e, ok := qa[minor]; ok && inLine(e.Version, minor) && newMinorRC.MatchString(e.Version) {
			out[minor] = e.Version
		}
	}
	return out, nil
}
