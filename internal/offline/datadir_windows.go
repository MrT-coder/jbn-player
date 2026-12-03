package offline

import "os"

// dataDir is %LOCALAPPDATA%: per machine, not roamed.
func dataDir() (string, error) { return os.UserCacheDir() }
