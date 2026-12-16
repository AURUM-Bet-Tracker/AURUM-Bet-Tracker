package analysis

import (
	"encoding/json"
	"errors"
)

// BackupFile validates the exact persisted bookmark format, using the same URL,
// ID and text rules as ordinary edits. Browser profiles are deliberately absent.
func ValidateBackupFile(data []byte) error {
	if len(data) > MaxCatalogBytes {
		return errors.New("Die Analyseliste ist zu groß")
	}
	var file catalogFile
	if json.Unmarshal(data, &file) != nil || file.Version != 1 || file.Sites == nil {
		return errors.New("Ungültige Analyseliste in der Sicherung")
	}
	_, err := normalizeSites(file.Sites)
	return err
}
func DefaultBackupFile() []byte {
	data, _ := json.Marshal(catalogFile{Version: 1, Sites: Sites()})
	return data
}
