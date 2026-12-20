package store

import "strconv"

// Key is how a user's record is named in the database.
func Key(id int) string { return "user:" + strconv.Itoa(id) }
