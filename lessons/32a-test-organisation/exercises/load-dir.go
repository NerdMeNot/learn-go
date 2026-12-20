package conf

// LoadDir reads every file ending in .conf directly inside dir (not in subfolders) and
// returns their contents by file name, without the extension: "db.conf" becomes "db".
// A missing dir is an error; an empty one gives an empty, non-nil map.
func LoadDir(dir string) (map[string]string, error) {
	panic("TODO: os.ReadDir, then os.ReadFile for each .conf entry that is not a folder")
}
