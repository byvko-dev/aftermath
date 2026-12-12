package private

import (
	"context"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/cufee/aftermath/cmd/core"
	"github.com/cufee/aftermath/cmd/core/tasks"
)

var validRealms = []string{"na", "eu", "as"}

func SaveRealmSnapshots(client core.Client) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		realm := r.PathValue("realm")
		if realm == "" {
			http.Error(w, "realm is required", http.StatusBadRequest)
			return
		}
		if !slices.Contains(validRealms, strings.ToLower(realm)) {
			http.Error(w, realm+" is not a valid realm", http.StatusBadRequest)
			return
		}

		ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
		defer cancel()
		db := client.Database()
		batch, err := tasks.BuildSnapshotTasks(ctx, db, realm)
		if err == nil {
			err = db.CreateTasks(ctx, batch...)
		}
		if err != nil {
			http.Error(w, "failed to create tasks: "+err.Error(), http.StatusBadRequest)
			return
		}

		w.Write([]byte("tasks scheduled"))
	}
}
