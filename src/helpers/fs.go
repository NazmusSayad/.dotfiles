package helpers

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"dotfiles/src/utils"

	"github.com/logrusorgru/aurora/v4"
	"github.com/otiai10/copy"
)

func CopyFile(source string, target string, inheritPerm bool) error {
	if !utils.IsFileExists(source) {
		fmt.Println(aurora.Red("UNEXPECTED: Source not found: " + source))
		return fmt.Errorf("source not found: %s", source)
	}
	if !inheritPerm {
		if err := ValidateInvokingUser(); err != nil {
			fmt.Println(aurora.Red("UNEXPECTED: " + err.Error()))
			return err
		}
	}

	if utils.IsFileExists(target) {
		removeErr := os.RemoveAll(target)
		if removeErr != nil {
			fmt.Println(aurora.Red("UNEXPECTED: Error deleting target: " + target))
			return removeErr
		}
	}

	createdDirs, ok := createTargetDirs(target)
	if !inheritPerm {
		defer ApplyUserOwnership(append(createdDirs, target)...)
	}
	if !ok {
		return fmt.Errorf("failed to create target directories for: %s", target)
	}

	err := copy.Copy(source, target, copy.Options{
		PreserveTimes: true,
		PreserveOwner: inheritPerm,
	})
	if err != nil {
		fmt.Println(aurora.BrightRed("UNEXPECTED: Error copying source: " + err.Error()))
		return fmt.Errorf("error copying source: %w", err)
	}

	if inheritPerm {
		inheritOwnership(target, createdDirs)
	}

	return nil
}

func GenerateSymlink(source string, target string, inheritPerm bool) error {
	if !utils.IsFileExists(source) {
		fmt.Println(aurora.Red("UNEXPECTED: Source not found: " + source))
		return fmt.Errorf("source not found: %s", source)
	}
	if !inheritPerm {
		if err := ValidateInvokingUser(); err != nil {
			fmt.Println(aurora.Red("UNEXPECTED: " + err.Error()))
			return err
		}
	}

	if utils.IsFileExists(target) {
		removeErr := os.RemoveAll(target)
		if removeErr != nil {
			fmt.Println(aurora.Red("UNEXPECTED: Error deleting target: " + target))
			return removeErr
		}
	}

	createdDirs, dirsOk := createTargetDirs(target)
	if !inheritPerm {
		defer ApplyUserOwnership(append(createdDirs, target)...)
	}
	if !dirsOk {
		return fmt.Errorf("failed to create target directories for: %s", target)
	}

	err := os.Symlink(source, target)
	if err != nil {
		fmt.Println(aurora.BrightRed("UNEXPECTED: Error creating symlink: " + err.Error()))
		return fmt.Errorf("error creating symlink: %w", err)
	}

	if inheritPerm {
		inheritOwnership(target, createdDirs)
	}

	return nil
}

func CreateSource(source string, kind string, inheritPerm bool) error {
	if !inheritPerm {
		if err := ValidateInvokingUser(); err != nil {
			fmt.Println(aurora.Red("UNEXPECTED: " + err.Error()))
			return err
		}
	}

	createdDirs, ok := createTargetDirs(source)
	if !inheritPerm {
		defer ApplyUserOwnership(append(createdDirs, source)...)
	}
	if !ok {
		return fmt.Errorf("failed to create source directories for: %s", source)
	}

	var err error
	switch kind {
	case "Folder":
		err = os.Mkdir(source, 0o755)
	case "File":
		err = os.WriteFile(source, nil, 0o644)
	default:
		err = fmt.Errorf("invalid create kind: %s", kind)
	}
	if err != nil {
		fmt.Println(aurora.BrightRed("UNEXPECTED: Error creating source: " + err.Error()))
		return fmt.Errorf("error creating source: %w", err)
	}

	if inheritPerm {
		inheritDirOwnership(append(createdDirs, source))
	}

	return nil
}

func LinkStatus(source string, target string) string {
	if _, err := os.Lstat(target); os.IsNotExist(err) {
		return "added"
	}
	if link, err := os.Readlink(target); err == nil && link == source {
		return "unchanged"
	}
	return "updated"
}

func CopyStatus(source string, target string) string {
	if _, err := os.Lstat(target); os.IsNotExist(err) {
		return "added"
	}

	sourceCount := 0
	walkErr := filepath.WalkDir(source, func(sourceFile string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		sourceCount++
		relative, _ := filepath.Rel(source, sourceFile)
		targetFile := filepath.Join(target, relative)
		targetInfo, err := os.Lstat(targetFile)
		if err != nil || targetInfo.IsDir() != entry.IsDir() {
			return errContentDiffers
		}
		if entry.IsDir() {
			return nil
		}
		sourceData, err := os.ReadFile(sourceFile)
		if err != nil {
			return err
		}
		targetData, err := os.ReadFile(targetFile)
		if err != nil || !bytes.Equal(sourceData, targetData) {
			return errContentDiffers
		}
		return nil
	})
	if walkErr != nil {
		return "updated"
	}

	targetCount := 0
	walkErr = filepath.WalkDir(target, func(_ string, _ fs.DirEntry, err error) error {
		targetCount++
		return err
	})
	if walkErr != nil || targetCount != sourceCount {
		return "updated"
	}
	return "unchanged"
}

var errContentDiffers = errors.New("content differs")

func createTargetDirs(target string) ([]string, bool) {
	targetDir := filepath.Dir(target)
	if utils.IsFileExists(targetDir) {
		return nil, true
	}

	var missing []string
	for dir := targetDir; !utils.IsFileExists(dir); dir = filepath.Dir(dir) {
		missing = append(missing, dir)
		if filepath.Dir(dir) == dir {
			break
		}
	}

	if err := os.MkdirAll(targetDir, 0o755); err != nil {
		fmt.Println(aurora.Red("UNEXPECTED: Error creating target directory: " + targetDir))
		return missing, false
	}

	for i, j := 0, len(missing)-1; i < j; i, j = i+1, j-1 {
		missing[i], missing[j] = missing[j], missing[i]
	}

	return missing, true
}
