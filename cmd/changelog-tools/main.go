package main

import (
	"bytes"
	"context"
	"debug/buildinfo"
	"fmt"
	"io"
	"log"
	"os"
	"os/exec"
	"strings"

	"github.com/spf13/cobra"
)

func mainInternal() error {
	//nolint:wrapcheck
	return NewApp().Execute()
}

func main() {
	err := mainInternal()
	if err != nil {
		log.Fatal(err)
	}
}

func NewApp() *cobra.Command {
	c := cobra.Command{
		Use:   "changelog-tools",
		Short: "changelog-tools",
		RunE: func(cmd *cobra.Command, args []string) error {
			return cmd.Help()
		},
	}

	c.AddCommand(
		NewVersionCommand(),
		NewAppendSectionCommand(),
	)

	return &c
}

func NewVersionCommand() *cobra.Command {
	var detail bool

	c := &cobra.Command{
		Use:   "version",
		Short: "show version",
		RunE: func(cmd *cobra.Command, args []string) error {
			return version(cmd.OutOrStdout(), detail)
		},
	}
	c.Flags().BoolVarP(&detail, "detail", "d", false, "show details")

	return c
}

func NewAppendSectionCommand() *cobra.Command {
	var (
		path    string
		section string
	)

	c := &cobra.Command{
		Use:   "append-section",
		Short: "append section to changelog",
		RunE: func(cmd *cobra.Command, args []string) error {
			f, err := os.OpenFile(path, os.O_RDWR, 0o644)
			if err != nil {
				return fmt.Errorf("cannot open changelog file: %w", err)
			}
			defer f.Close()

			var bs bytes.Buffer

			err = appendSection(f, &bs, section, args)
			if err != nil {
				return fmt.Errorf("cannot append section: %w", err)
			}

			err = f.Truncate(0)
			if err != nil {
				return fmt.Errorf("cannot truncate changelog file: %w", err)
			}

			_, err = f.Seek(0, io.SeekStart)
			if err != nil {
				return fmt.Errorf("cannot seek changelog file: %w", err)
			}

			_, err = io.Copy(f, &bs)
			if err != nil {
				return fmt.Errorf("cannot write changelog file: %w", err)
			}

			return nil
		},
	}
	c.Flags().StringVarP(&path, "path", "p", "CHANGELOG.md", "path to changelog file")
	c.Flags().StringVarP(&section, "section", "s", "## [Unreleased]", "section to append to")

	return c
}

func updateSection(content string, section string, appendContent string) string {
	appendContent = strings.ReplaceAll(appendContent, section, "")
	appendContent = strings.Trim(strings.TrimSpace(appendContent), "\n")

	hasSection := strings.Index(content, section)
	if hasSection == -1 {
		content += "\n" + section + "\n" + appendContent + "\n"
		return content
	}

	return strings.ReplaceAll(content, section, section+"\n"+appendContent)
}

func appendSection(r io.Reader, w io.Writer, section string, args []string) error {
	bs, err := io.ReadAll(r)
	if err != nil {
		return fmt.Errorf("cannot read content from reader: %w", err)
	}

	var out bytes.Buffer

	execCmd := exec.CommandContext(context.Background(), args[0], args[1:]...) //nolint:gosec
	execCmd.Stdout = &out
	execCmd.Stderr = os.Stderr

	err = execCmd.Run()
	if err != nil {
		return fmt.Errorf("command execution failed: %w", err)
	}

	updated := updateSection(string(bs), section, strings.TrimSpace(out.String()))

	_, err = io.WriteString(w, updated)
	if err != nil {
		return fmt.Errorf("cannot write updated content: %w", err)
	}

	return nil
}

func version(w io.Writer, detail bool) error {
	path, err := os.Executable()
	if err != nil {
		return fmt.Errorf("cannot get executable path: %w", err)
	}

	info, err := buildinfo.ReadFile(path)
	if err != nil {
		return fmt.Errorf("cannot read buildinfo: %w", err)
	}

	fmt.Fprintf(w, "go version: %s\n", info.GoVersion)
	fmt.Fprintf(w, "path: %s\n", info.Path)
	fmt.Fprintf(w, "mod: %s\n", info.Main.Path)
	fmt.Fprintf(w, "module version: %s\n", info.Main.Version)

	if detail {
		fmt.Fprintln(w)
		fmt.Fprintln(w, info)
	}

	return nil
}
