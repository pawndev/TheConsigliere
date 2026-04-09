package version

import "os"

var (
	Version   = "dev"
	GitCommit = "unknown"
	BuildDate = "unknown"
	BuildType = "Dev"
)

type BuildInfo struct {
	Version   string
	GitCommit string
	BuildDate string
	BuildType string
}

func Get() BuildInfo {
	v := Version
	if override := os.Getenv("CONSIGLIERE_VERSION"); override != "" {
		v = override
	}
	return BuildInfo{
		Version:   v,
		GitCommit: GitCommit,
		BuildDate: BuildDate,
		BuildType: BuildType,
	}
}
