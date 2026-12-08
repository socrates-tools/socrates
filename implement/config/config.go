package config

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/socrates-tools/socrates/internal/refusal"
	"github.com/socrates-tools/socrates/internal/settingsmenu"
	"github.com/socrates-tools/socrates/internal/state"
	"go.yaml.in/yaml/v3"
)

const (
	DefaultConcurrency = 4
	DefaultModel       = "sonnet"
	DefaultEffort      = "medium"

	DefaultCodexEffort = "medium"

	DefaultAdvisorModel       = "fable"
	DefaultAdvisorEffort      = "medium"
	DefaultAdvisorCodexModel  = "gpt-6.2-astra"
	DefaultAdvisorCodexEffort = "medium"
)

const defaultBranchesKey = "default_branches"

var efforts = []string{"low", "medium", "high", "xhigh", "max"}

var codexEfforts = []string{"none", "minimal", "low", "medium", "high", "xhigh", "max", "ultra"}

func Efforts() []string {
	return slices.Clone(efforts)
}

func CodexEfforts() []string {
	return slices.Clone(codexEfforts)
}

type Config struct {
	Concurrency *Count `yaml:"concurrency"`
	Roles       Roles  `yaml:"roles"`

	DefaultBranches map[string]string `yaml:"default_branches"`
}

func (c Config) DefaultBranchOf(repository string) string {
	return c.DefaultBranches[repository]
}

func RememberDefaultBranch(path, repository, branch string) error {
	return savingTo(path).WriteKey([]string{defaultBranchesKey, repository}, branch)
}

func ForgetDefaultBranch(path, repository string) error {
	return savingTo(path).RemoveKey([]string{defaultBranchesKey, repository})
}

func savingTo(path string) settingsmenu.Definition {
	return settingsmenu.Definition{Path: path, Parse: Parse, MenuCommand: savingCommand}
}

type Count int

func (c *Count) UnmarshalYAML(node *yaml.Node) error {
	whole, err := strconv.Atoi(node.Value)
	if err != nil {
		return fmt.Errorf(notAWholeNumber, node.Line, node.Value)
	}
	*c = Count(whole)
	return nil
}

type Roles struct {
	Implementer Role `yaml:"implementer"`
	Advisor     Role `yaml:"advisor"`
}

type Role struct {
	Model  string    `yaml:"model"`
	Effort string    `yaml:"effort"`
	Codex  CodexRole `yaml:"codex"`
}

type CodexRole struct {
	Model  string `yaml:"model"`
	Effort string `yaml:"effort"`
}

func Path() (string, error) {
	return state.Implement.Configuration()
}

func Load() (Config, error) {
	path, err := Path()
	if err != nil {
		return Config{}, err
	}
	return LoadFrom(path)
}

func LoadFrom(path string) (Config, error) {
	content, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return Config{}, nil
	}
	if err != nil {
		return Config{}, refusal.New(unreadableFile, path, err)
	}
	return read(path, content)
}

func Parse(path string, content []byte) error {
	_, err := read(path, content)
	return err
}

func read(path string, content []byte) (Config, error) {
	var stated Config
	decoder := yaml.NewDecoder(bytes.NewReader(content))
	decoder.KnownFields(true)
	if err := decoder.Decode(&stated); err != nil && !errors.Is(err, io.EOF) {
		return Config{}, refusal.New(unparsableFile, path, err)
	}
	if err := stated.validate(); err != nil {
		return Config{}, refusal.New(statesSomethingUnusable, path, err)
	}
	return stated, nil
}

func (c Config) validate() error {
	if c.Concurrency != nil && *c.Concurrency < 1 {
		return fmt.Errorf(concurrencyNotPositive, *c.Concurrency)
	}
	if strings.ContainsAny(c.Roles.Implementer.Model, " \t\r\n") {
		return fmt.Errorf(modelHasWhitespace, c.Roles.Implementer.Model)
	}
	if effort := c.Roles.Implementer.Effort; effort != "" && !slices.Contains(efforts, effort) {
		return fmt.Errorf(unknownEffort, effort, efforts)
	}
	if strings.ContainsAny(c.Roles.Implementer.Codex.Model, " \t\r\n") {
		return fmt.Errorf(codexModelHasWhitespace, c.Roles.Implementer.Codex.Model)
	}
	if effort := c.Roles.Implementer.Codex.Effort; effort != "" && !slices.Contains(codexEfforts, effort) {
		return fmt.Errorf(unknownCodexEffort, effort, codexEfforts)
	}
	if strings.ContainsAny(c.Roles.Advisor.Model, " \t\r\n") {
		return fmt.Errorf(advisorModelHasWhitespace, c.Roles.Advisor.Model)
	}
	if effort := c.Roles.Advisor.Effort; effort != "" && !slices.Contains(efforts, effort) {
		return fmt.Errorf(unknownAdvisorEffort, effort, efforts)
	}
	if strings.ContainsAny(c.Roles.Advisor.Codex.Model, " \t\r\n") {
		return fmt.Errorf(advisorCodexModelHasWhitespace, c.Roles.Advisor.Codex.Model)
	}
	if effort := c.Roles.Advisor.Codex.Effort; effort != "" && !slices.Contains(codexEfforts, effort) {
		return fmt.Errorf(unknownAdvisorCodexEffort, effort, codexEfforts)
	}
	for repository, branch := range c.DefaultBranches {
		if !filepath.IsAbs(repository) {
			return fmt.Errorf(repositoryNotAbsolute, repository)
		}
		if branch == "" || strings.ContainsAny(branch, " \t\r\n") {
			return fmt.Errorf(branchNotUsable, repository, branch)
		}
	}
	return nil
}
