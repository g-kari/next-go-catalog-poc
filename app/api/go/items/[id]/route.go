package items

import (
	"encoding/json"
	"net/http"
	"regexp"
)

var itemID = regexp.MustCompile("^[0-9]{1,8}$")

func GET(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if !itemID.MatchString(id) {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("X-Catalog-Runtime", "go-wasm")
	json.NewEncoder(w).Encode(map[string]string{"id": id, "name": "Demo item " + id, "method": r.Method})
}
