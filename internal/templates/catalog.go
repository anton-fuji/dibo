package templates

// Info describes a built-in template for completion and interactive selection.
type Info struct {
	Name        string
	Description string
	Keywords    string
}

var metadata = map[string]Info{
	"C":       {Description: "C and C++ build artifacts", Keywords: "cpp cmake"},
	"Common":  {Description: "Version control, editor and OS files", Keywords: "git defaults"},
	"Dart":    {Description: "Dart and Flutter build artifacts", Keywords: "flutter pub"},
	"Elixir":  {Description: "Elixir dependencies and build output", Keywords: "mix beam"},
	"Go":      {Description: "Go binaries and test output", Keywords: "golang"},
	"Java":    {Description: "Java and Kotlin build artifacts", Keywords: "kotlin gradle maven jvm"},
	"Node":    {Description: "JavaScript and Node.js dependencies", Keywords: "js ts typescript npm pnpm yarn"},
	"PHP":     {Description: "PHP dependencies and caches", Keywords: "composer"},
	"Python":  {Description: "Python caches and virtual environments", Keywords: "py pip uv venv"},
	"Ruby":    {Description: "Ruby and Rails artifacts", Keywords: "rails bundler gem"},
	"Rust":    {Description: "Rust build artifacts", Keywords: "cargo"},
	"Scala":   {Description: "Scala and sbt build artifacts", Keywords: "sbt jvm"},
	"Secrets": {Description: ".env files, keys and certificates", Keywords: "creds credentials pem"},
	"Swift":   {Description: "Swift and Xcode build artifacts", Keywords: "spm xcode"},
	"dotNet":  {Description: ".NET build artifacts", Keywords: ".net csharp c# nuget"},
}

// Catalog lists the embedded templates with their display metadata.
func Catalog() ([]Info, error) {
	names, err := List()
	if err != nil {
		return nil, err
	}
	items := make([]Info, 0, len(names))
	for _, name := range names {
		info := metadata[name]
		info.Name = name
		items = append(items, info)
	}
	return items, nil
}
