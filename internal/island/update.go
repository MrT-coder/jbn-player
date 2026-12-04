package island

import (
	"context"
	"time"

	"jbnplayer/internal/update"
)

type updateResult struct {
	update.Info
	Error string `json:"error,omitempty"`
}

// UpdateInfo tells whether a newer release is out (GitHub is asked at most
// once a day; force is the "Check now" button).
func (s *service) UpdateInfo(force bool) updateResult {
	path, err := update.DefaultPath()
	if err != nil {
		return updateResult{Info: update.Info{Current: update.Version}, Error: err.Error()}
	}
	info, err := update.Check(context.Background(), path, time.Now(), force)
	if err != nil {
		return updateResult{Info: info, Error: err.Error()}
	}
	return updateResult{Info: info}
}

// UpdateDo runs "install" (start the installer, which restarts jbn-player)
// or "dismiss" (hide the notice for version v).
func (s *service) UpdateDo(op, v string) updateResult {
	path, err := update.DefaultPath()
	if err == nil {
		switch op {
		case "install":
			err = update.Install(path)
		case "dismiss":
			err = update.Dismiss(path, v)
		}
	}
	if err != nil {
		return updateResult{Error: err.Error()}
	}
	return updateResult{}
}
