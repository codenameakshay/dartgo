package project

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/codenameakshay/dartgo/internal/ast"
	"github.com/codenameakshay/dartgo/internal/astbuilder"
)

// SDKLibrary is a dart: library: its short name (dart:core) and the path of its
// defining file, relative to the SDK's lib directory or, for an embedder, absolute.
type SDKLibrary struct{ ShortName, Path string }

// SDK is the Dart SDK a context resolves dart: URIs against: the SDK folder or an
// embedder such as sky_engine, whose _embedder.yaml maps the libraries.
type SDK struct {
	Embedder    bool
	Dir         string
	Libs        []SDKLibrary
	LangVersion Version
	Allowed     AllowedExperiments
	index       map[string]int
}

// AllowedExperiments is allowed_experiments.json.
type AllowedExperiments struct {
	SDKDefault []string
	SDKLibs    map[string][]string
	Packages   map[string][]string
}

func (s *SDK) setLibrary(name, path string) {
	if i, ok := s.index[name]; ok {
		s.Libs[i].Path = path
		return
	}
	s.index[name] = len(s.Libs)
	s.Libs = append(s.Libs, SDKLibrary{name, path})
}

func (s *SDK) library(name string) *SDKLibrary {
	if i, ok := s.index[name]; ok {
		return &s.Libs[i]
	}
	return nil
}

func (s *SDK) libDir() string { return filepath.Join(s.Dir, "lib") }

// LoadSDK reads the SDK at dir. The workspace decides whether sky_engine's embedder
// takes over: a package sky_engine with a readable _embedder.yaml in its lib folder.
func LoadSDK(dir string, ws *Workspace) *SDK {
	s := &SDK{Dir: dir, index: map[string]int{}}
	if v, err := os.ReadFile(filepath.Join(dir, "version")); err == nil {
		parts := strings.Split(strings.TrimSpace(string(v)), ".")
		if len(parts) >= 2 {
			major, e1 := strconv.Atoi(parts[0])
			minor, e2 := strconv.Atoi(parts[1])
			if e1 == nil && e2 == nil {
				s.LangVersion = Version{major, minor}
			}
		}
	}
	for _, f := range []string{
		filepath.Join(s.libDir(), "_internal", "sdk_library_metadata", "lib", "libraries.dart"),
		filepath.Join(s.libDir(), "_internal", "libraries.dart"),
	} {
		if data, err := os.ReadFile(f); err == nil {
			s.readLibraries(data)
			break
		}
	}
	if pkg := ws.Packages.Get("sky_engine"); pkg != nil {
		libFolder := pkg.LibDir()
		if data, err := os.ReadFile(filepath.Join(libFolder, "_embedder.yaml")); err == nil {
			if root, err := ParseYAMLNode(string(data)); err == nil && root != nil && root.Kind == MapNode {
				s.Embedder = true
				s.Libs, s.index = nil, map[string]int{}
				if libs := root.ValueAt("embedded_libs"); libs != nil && libs.Kind == MapNode {
					for i, k := range libs.Keys {
						name, ok1 := k.String()
						file, ok2 := libs.Vals[i].String()
						if ok1 && ok2 && strings.HasPrefix(name, "dart:") {
							s.setLibrary(name, filepath.Clean(filepath.Join(libFolder, file)))
						}
					}
				}
			}
		}
	}
	s.Allowed = s.loadAllowed()
	return s
}

func (s *SDK) readLibraries(data []byte) {
	res := astbuilder.ParseString(data)
	if res.Unit == nil || len(res.Diagnostics) > 0 {
		return
	}
	ast.Walk(res.Unit, func(n ast.Node) bool {
		entry, ok := n.(*ast.MapLiteralEntry)
		if !ok {
			return true
		}
		key, ok := entry.Key().(*ast.SimpleStringLiteral)
		if !ok {
			return false
		}
		create, ok := entry.Value().(*ast.InstanceCreationExpression)
		if !ok {
			return false
		}
		path := ""
		for _, arg := range create.ArgumentList().Arguments().Slice() {
			switch a := arg.(type) {
			case *ast.SimpleStringLiteral:
				path = a.Value()
			case *ast.NamedArgument:
				if a.Name().Lexeme() == "dart2jsPath" {
					if lit, ok := a.ArgumentExpression().(*ast.SimpleStringLiteral); ok {
						path = lit.Value()
					}
				}
			}
		}
		s.setLibrary("dart:"+key.Value(), path)
		return false
	})
}

func (s *SDK) allowedPath() string {
	if !s.Embedder {
		return filepath.Join(s.libDir(), "_internal", "allowed_experiments.json")
	}
	core := s.library("dart:core")
	if core == nil {
		return ""
	}
	return filepath.Join(filepath.Dir(filepath.Dir(core.Path)), "_internal", "allowed_experiments.json")
}

func (s *SDK) loadAllowed() AllowedExperiments {
	empty := AllowedExperiments{SDKLibs: map[string][]string{}, Packages: map[string][]string{}}
	p := s.allowedPath()
	if p == "" {
		return empty
	}
	data, err := os.ReadFile(p)
	if err != nil {
		return empty
	}
	var raw struct {
		Version        any                       `json:"version"`
		ExperimentSets map[string][]string       `json:"experimentSets"`
		SDK            map[string]map[string]any `json:"sdk"`
		Packages       map[string]map[string]any `json:"packages"`
	}
	if json.Unmarshal(data, &raw) != nil {
		return empty
	}
	if v, ok := raw.Version.(float64); !ok || v != 1 || raw.ExperimentSets == nil || raw.SDK == nil {
		return empty
	}
	set := func(m map[string]any) ([]string, bool) {
		name, ok := m["experimentSet"].(string)
		if !ok {
			return nil, false
		}
		l, ok := raw.ExperimentSets[name]
		return l, ok
	}
	out := AllowedExperiments{SDKLibs: map[string][]string{}, Packages: map[string][]string{}}
	def, ok := raw.SDK["default"]
	if !ok {
		return empty
	}
	if out.SDKDefault, ok = set(def); !ok {
		return empty
	}
	if libs, ok := raw.SDK["libraries"]; ok {
		for name, v := range libs {
			m, ok := v.(map[string]any)
			if !ok {
				return empty
			}
			if out.SDKLibs[name], ok = set(m); !ok {
				return empty
			}
		}
	}
	for name, m := range raw.Packages {
		if out.Packages[name], ok = set(m); !ok {
			return empty
		}
	}
	return out
}

// ForSDKLibrary is AllowedExperiments.forSdkLibrary.
func (a AllowedExperiments) ForSDKLibrary(name string) []string {
	if l, ok := a.SDKLibs[name]; ok {
		return l
	}
	return a.SDKDefault
}

// MapDartURI is mapDartUri: the file a dart: URI string names, or "" if there is none.
func (s *SDK) MapDartURI(dartURI string) string {
	libraryName, relativePath := dartURI, ""
	if i := strings.IndexByte(dartURI, '/'); i >= 0 {
		libraryName, relativePath = dartURI[:i], dartURI[i+1:]
	}
	lib := s.library(libraryName)
	if lib == nil {
		return ""
	}
	if s.Embedder {
		srcPath := lib.Path
		if relativePath != "" {
			i := strings.LastIndexByte(lib.Path, filepath.Separator)
			if i == -1 {
				return ""
			}
			srcPath = lib.Path[:i+1] + relativePath
		}
		return filepath.Clean(srcPath)
	}
	file := JoinPath(s.libDir(), lib.Path)
	if relativePath != "" {
		file = JoinPath(filepath.Dir(file), relativePath)
	}
	return file
}

// PathToURI is pathToUri: the dart: URI of a file in the SDK, or "".
func (s *SDK) PathToURI(path string) string {
	for _, lib := range s.Libs {
		if filepath.IsAbs(lib.Path) && lib.Path == path {
			return lib.ShortName
		}
	}
	for _, lib := range s.Libs {
		if filepath.IsAbs(lib.Path) {
			if rel, ok := relativePathIfInside(lib.Path, path, false); ok {
				return lib.ShortName + "/" + filepath.ToSlash(rel)
			}
		}
	}
	var filePath string
	if s.Embedder {
		filePath = filepath.ToSlash(path)
	} else {
		prefix := s.libDir() + string(filepath.Separator)
		if !strings.HasPrefix(path, prefix) {
			return ""
		}
		filePath = filepath.ToSlash(path[len(prefix):])
	}
	for _, lib := range s.Libs {
		if lib.Path == filePath {
			return lib.ShortName
		}
	}
	for _, lib := range s.Libs {
		if rel, ok := relativePathIfInside(lib.Path, filePath, true); ok {
			return lib.ShortName + "/" + rel
		}
	}
	return ""
}

func relativePathIfInside(libraryPath, filePath string, ignoreSeparator bool) (string, bool) {
	minLength := len(libraryPath)
	if len(filePath) < minLength {
		minLength = len(filePath)
	}
	same := 0
	for i := 0; i < minLength; i++ {
		if libraryPath[i] == filePath[i] {
			same++
		} else if ignoreSeparator && (libraryPath[i] == '/' || libraryPath[i] == '\\') && (filePath[i] == '/' || filePath[i] == '\\') {
			same++
		} else {
			break
		}
	}
	for i := same; i < len(libraryPath); i++ {
		if libraryPath[i] == '/' || libraryPath[i] == '\\' {
			return "", false
		}
	}
	for i := same; i >= 0; i-- {
		if i < len(libraryPath) && (libraryPath[i] == '/' || libraryPath[i] == '\\') {
			return filePath[i+1:], true
		}
	}
	return "", false
}
