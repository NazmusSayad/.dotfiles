package symlink

import (
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path"
	"path/filepath"
	"runtime"
	"slices"
	"strings"

	helpers "dotfiles/src/helpers"
	"dotfiles/src/utils"

	"github.com/logrusorgru/aurora/v4"
)

const githubSkillsDir = "~/.cache/dotfiles-skills"

func readGithubSkillSources() map[string]StringOrArray {
	sources := helpers.ReadConfig[map[string]StringOrArray]("@/agents/agents.skills.yml")
	for source := range sources {
		if !strings.HasPrefix(source, "github:") {
			panic(fmt.Sprintf("SKILLS: %s in agents.skills.yml must start with github:", source))
		}
	}
	return sources
}

func localSkillDirs() []string {
	osName := map[string]string{"windows": "win", "darwin": "mac", "linux": "linux"}[runtime.GOOS]
	if osName == "" {
		panic("SKILLS: unsupported OS " + runtime.GOOS)
	}

	var dirs []string
	for _, root := range []string{"@/", "#/"} {
		for _, dir := range []string{"skills", "skills." + osName, ".local/skills"} {
			if utils.IsFileExists(helpers.ResolvePath(root + dir)) {
				dirs = append(dirs, root+dir)
			}
		}
	}
	return dirs
}

func skillSourceDir(source string) string {
	if repo, ok := strings.CutPrefix(source, "github:"); ok {
		return githubSkillsDir + "/" + repo
	}
	return source
}

func updateGithubSkills(sources map[string]StringOrArray) {
	cacheDir := helpers.ResolvePath(githubSkillsDir)
	if !utils.IsFileExists(cacheDir) && helpers.CreateSource(cacheDir, "Folder", false) != nil {
		panic("SKILLS: cannot create " + cacheDir)
	}

	wanted := []string{}
	for _, source := range slices.Sorted(maps.Keys(sources)) {
		repo := strings.TrimPrefix(source, "github:")
		dir := helpers.ResolvePath(skillSourceDir(source))
		wanted = append(wanted, dir)
		fmt.Println(aurora.Blue(source))

		commands := [][]string{{"git", "clone", "--depth", "1", "https://github.com/" + repo + ".git", dir}}
		if utils.IsFileExists(dir) {
			commands = [][]string{
				{"git", "-C", dir, "fetch", "--depth", "1", "origin", "HEAD"},
				{"git", "-C", dir, "reset", "--hard", "FETCH_HEAD"},
			}
		}
		for _, command := range commands {
			if err := helpers.ExecNativeCommand(command); err != nil {
				panic(fmt.Sprintf("SKILLS: failed to update %s: %v", source, err))
			}
		}
		fmt.Println()
	}

	clones, err := filepath.Glob(filepath.Join(cacheDir, "*", "*"))
	if err != nil {
		panic(fmt.Sprintf("SKILLS: cannot list skill repos: %v", err))
	}
	for _, clone := range clones {
		if slices.Contains(wanted, clone) {
			continue
		}
		fmt.Println(aurora.Yellow("Deleting unused skill repo: " + clone))
		if err := os.RemoveAll(clone); err != nil {
			panic(fmt.Sprintf("SKILLS: cannot delete %s: %v", clone, err))
		}
	}

	helpers.ApplyUserOwnership(cacheDir)
}

func getSkillsSymlinks() []Config {
	sources := readGithubSkillSources()
	updateGithubSkills(sources)
	for _, dir := range localSkillDirs() {
		sources[dir] = StringOrArray{"*"}
	}

	var configs []Config
	for _, source := range slices.Sorted(maps.Keys(sources)) {
		dir := skillSourceDir(source)
		root := helpers.ResolvePath(dir)

		found := map[string]string{}
		err := filepath.WalkDir(root, func(current string, entry fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if !entry.IsDir() {
				return nil
			}
			if entry.Name() == ".git" {
				return filepath.SkipDir
			}
			if !utils.IsFileExists(filepath.Join(current, "SKILL.md")) {
				return nil
			}
			if _, exists := found[entry.Name()]; exists {
				return fmt.Errorf("skill %s exists twice", entry.Name())
			}

			rel, err := filepath.Rel(root, current)
			if err != nil {
				return err
			}
			found[entry.Name()] = path.Join(dir, filepath.ToSlash(rel))
			return filepath.SkipDir
		})
		if err != nil {
			panic(fmt.Sprintf("SKILLS: cannot read %s: %v", source, err))
		}

		names := sources[source]
		if slices.Equal(names, StringOrArray{"*"}) {
			names = slices.Sorted(maps.Keys(found))
		}

		for _, name := range names {
			skillSource, exists := found[name]
			if !exists {
				panic(fmt.Sprintf("SKILLS: skill %s not found in %s", name, source))
			}
			configs = append(configs, Config{
				Source:      skillSource,
				LinkTargets: []string{"~/.agents/skills/" + name},
				Expanded:    true,
			})
		}
	}

	return configs
}
