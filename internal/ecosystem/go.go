package ecosystem

import (
	"path/filepath"

	"golang.org/x/mod/modfile"
)

// Go detects Go modules via go.mod and infers in-repo dependencies from local
// replace directives and require entries matching another module in the repo.
var Go = Ecosystem{
	Language:     LangGo,
	Color:        ColorCyan,
	Icon:         "\U000f07d3",
	Detect:       detectGo,
	Dependencies: depsGo,
}

// GoWorkUsesRoot reports whether <root>/go.work exists and explicitly includes
// the repository root "." in a use directive.
func GoWorkUsesRoot(root string) (bool, error) {
	path := filepath.Join(root, "go.work")
	data, ok, err := readOptional(path)
	if err != nil || !ok {
		return false, err
	}
	wf, err := modfile.ParseWork(path, data, nil)
	if err != nil {
		return false, err
	}
	for _, u := range wf.Use {
		if filepath.Clean(u.Path) == "." {
			return true, nil
		}
	}
	return false, nil
}

func detectGo(dir string) (Meta, bool, error) {
	path := filepath.Join(dir, "go.mod")
	data, ok, err := readOptional(path)
	if err != nil || !ok {
		return Meta{}, false, err
	}
	mf, err := modfile.Parse(path, data, nil)
	if err != nil {
		return Meta{}, false, err
	}
	var id string
	if mf.Module != nil {
		id = mf.Module.Mod.Path
	}
	return Meta{ID: id}, true, nil
}

func depsGo(p Target, repo Repo) ([]string, error) {
	path := filepath.Join(p.Dir, "go.mod")
	data, ok, err := readOptional(path)
	if err != nil || !ok {
		return nil, err
	}
	mf, err := modfile.Parse(path, data, nil)
	if err != nil {
		return nil, err
	}

	deps := newDepSet(p.Name)
	for _, r := range mf.Replace {
		np := r.New.Path
		if np != "" && (np[0] == '.' || np[0] == '/') {
			deps.addPath(p.Dir, np, repo)
		}
	}
	goIDs := repo.ByID[LangGo]
	for _, req := range mf.Require {
		deps.add(goIDs[req.Mod.Path])
	}
	return deps.list, nil
}
