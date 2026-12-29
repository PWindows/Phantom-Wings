package cmd

// Use the fallback limits on systems without RLIMIT_NOFILE.
func connectionLimits() (int, int) { return 3072, 1024 }
