package cli

import (
	"errors"
	"fmt"
	"io/fs"
	"sort"

	"github.com/ps2build/ps2build/internal/utils"
	"github.com/spf13/cobra"

	"github.com/ps2build/ps2build/internal/versions"
)

var versionCmd = &cobra.Command{
	Use:   "version",
	Short: "Print ps2build's version and the installed component versions",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		out := cmd.OutOrStdout()
		fmt.Fprintf(out, "ps2build %s\n", version)
		fmt.Fprint(out, thirdPartyNoticePointer)

		sdkRoot := utils.DetectSDKRoot()
		v, err := versions.Load(sdkRoot)
		if err != nil {
			errOut := cmd.ErrOrStderr()
			if errors.Is(err, fs.ErrNotExist) {
				fmt.Fprintf(errOut, "ps2build: no versions.yaml in %s; no installed components recorded\n", sdkRoot)
			} else {
				// err already names the file's path, from os.ReadFile or from versions.Load's parse error.
				fmt.Fprintf(errOut, "ps2build: cannot read versions.yaml: %v\n", err)
			}
			return nil
		}

		fmt.Fprint(out, "\nInstalled components:\n")
		names := make([]string, 0, len(v.Components))
		width := 0
		for name := range v.Components {
			names = append(names, name)
			if len(name) > width {
				width = len(name)
			}
		}
		sort.Strings(names)
		for _, name := range names {
			tag := v.Components[name]
			// The ps2build row is the tag the last update recorded, which differs from the running executable
			// when that was replaced by other means (a local build, a copy by hand).
			if name == componentPS2Build && tag != version {
				fmt.Fprintf(out, "  %-*s  %s  (recorded by the last update; this executable is %s)\n", width, name, tag, version)
				continue
			}
			fmt.Fprintf(out, "  %-*s  %s\n", width, name, tag)
		}
		return nil
	},
}

func init() {
	rootCmd.AddCommand(versionCmd)
}
