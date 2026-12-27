package viper

import (
	"os"
	"path/filepath"

	"github.com/sagikazarmark/locafero"
	"github.com/spf13/afero"
)

// ExperimentalFinder tells Viper to use the new Finder interface for finding configuration files.
func ExperimentalFinder() Option {
	return optionFunc(func(v *Viper) {
		v.experimentalFinder = true
	})
}

// Search for a config file.
func (v *Viper) findConfigFile() (string, error) {
	finder := v.finder

	if finder == nil && v.experimentalFinder {
		var names []string

		if v.configType != "" {
			names = locafero.NameWithOptionalExtensions(v.configName, SupportedExts...)
		} else {
			names = locafero.NameWithExtensions(v.configName, SupportedExts...)
		}

		finder = locafero.Finder{
			Paths: v.configPaths,
			Names: names,
			Type:  locafero.FileTypeFile,
		}
	}

	if finder != nil {
		return v.findConfigFileWithFinder(finder)
	}

	return v.findConfigFileOld()
}

func (v *Viper) findConfigFileWithFinder(finder Finder) (string, error) {
	results, err := finder.Find(v.fs)
	if err != nil {
		return "", err
	}

	if len(results) == 0 {
		return "", ConfigFileNotFoundError{name: v.configName, locations: v.configPaths}
	}

	// We call clean on the final result to ensure that the path is in its canonical form.
	// This is mostly for consistent path handling and to make sure tests pass.
	return results[0], nil
}

// Search all configPaths for any config file.
// Returns the first path that exists (and is a config file).
func (v *Viper) findConfigFileOld() (string, error) {
	v.logger.Info("searching for config in paths", "paths", v.configPaths)

	for _, cp := range v.configPaths {
		file, err := v.searchInPath(cp)
		if err != nil || file != "" {
			return file, err
		}
	}
	return "", ConfigFileNotFoundError{name: v.configName, locations: v.configPaths}
}

func (v *Viper) searchInPath(in string) (string, error) {
	v.logger.Debug("searching for config in path", "path", in)
	for _, ext := range SupportedExts {
		filename := filepath.Join(in, v.configName+"."+ext)
		v.logger.Debug("checking if file exists", "file", filename)
		found, err := exists(v.fs, filename)
		if err != nil {
			return "", err
		}
		if found {
			v.logger.Debug("found file", "file", filename)
			return filename, nil
		}
	}

	if v.configType != "" {
		filename := filepath.Join(in, v.configName)
		found, err := exists(v.fs, filename)
		if err != nil {
			return "", err
		}
		if found {
			return filename, nil
		}
	}

	return "", nil
}

// exists checks if file exists.
func exists(fs afero.Fs, path string) (bool, error) {
	stat, err := fs.Stat(path)
	if err == nil {
		return !stat.IsDir(), nil
	}
	if os.IsNotExist(err) {
		return false, nil
	}
	return false, err
}
