package types

// Roots holds native directories and the supported directory variables. Explicit
// ${NAME:-fallback} uses Environment; plain ${NAME} may use DefaultEnvironment.
type Roots struct {
	Home, XDG, Catalog, OS string
	Environment            map[string]string
	DefaultEnvironment     map[string]string
	DirectoryLists         map[string][]string
	ConfigDirectories      []string
	LookupEnv              func(string) string
}
