package parallel

import "strconv"

// Key builds a cache key such as "user:42".
func Key(id int) string {
	return "user:" + strconv.Itoa(id)
}
