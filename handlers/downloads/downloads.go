package downloads

import (
	"fmt"
	"strings"

	"go.laravel.com/web"

	"app/concepts/bookmark"
	"app/concepts/narration"
	"app/models"
)

// File is one thing a device keeps for an offline article: its reader page,
// and its narration once the recording is finished.
type File struct {
	ID    int64  `json:"id"`
	Page  string `json:"page"`
	Audio string `json:"audio,omitempty"`
}

// Index tells a device that has saved the list offline what the list holds:
// every bookmark's reader page, and its narration once it's finished. The
// device deletes anything it holds that isn't listed.
func Index(r *web.Request) *web.Response {
	saved, err := bookmark.List(r, models.CurrentUser(r).ID)
	if err != nil {
		return web.Fail(err)
	}

	files := make([]File, 0, len(saved))
	for _, b := range saved {
		file := File{ID: b.ID, Page: fmt.Sprintf("/bookmarks/%d", b.ID)}

		recording, err := narration.Find(r, b.ID)
		if err != nil {
			return web.Fail(err)
		}
		if recording != nil && recording.Status == narration.Ready && strings.HasSuffix(recording.AudioURL, ".m4a") {
			file.Audio = recording.AudioURL
		}

		files = append(files, file)
	}

	return web.JSON(map[string]any{"downloads": files})
}
