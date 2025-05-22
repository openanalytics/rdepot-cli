// Copyright 2020-2024 Open Analytics
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//      http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"

	"openanalytics.eu/rdepot/cli/client"
)

func init() {
	packagesSubmitCmd.Flags().StringVarP(&repository, "repo", "r", "", "repository to upload to")
	packagesSubmitCmd.PersistentFlags().StringVarP(&filePath, "file", "f", "", "R package archive to upload")
	packagesSubmitCmd.PersistentFlags().BoolVarP(&replace, "replace", "", false, "replace existing package version")
	packagesSubmitCmd.PersistentFlags().BoolVarP(&strict, "strict", "", true, "convert warnings into errors")
	packagesSubmitCmd.PersistentFlags().BoolVarP(&generateManual, "generate-manual", "", true, "generate a manual for the submitted package")
	packagesSubmitCmd.Flags().StringVarP(&notes, "notes", "m", "", "notes/changes to add to the submission")
	packagesSubmitCmd.Flags().BoolVarP(&binary, "binary", "b", false, "submit a binary package. Requires --rver, --arch and --dist to be specified. Automatically disables --generate-manual.")
	packagesSubmitCmd.Flags().StringVarP(&rVersion, "rver", "", "", "R version for the binary package submission")
	packagesSubmitCmd.Flags().StringVarP(&architecture, "arch", "", "", "architecture for the binary package submission")
	packagesSubmitCmd.Flags().StringVarP(&distribution, "dist", "", "", "distribution for the binary package submission")

	viper.BindPFlag("repo", packagesSubmitCmd.Flags().Lookup("repo"))
	viper.BindPFlag("file", packagesSubmitCmd.PersistentFlags().Lookup("file"))
	viper.BindPFlag("replace", packagesSubmitCmd.PersistentFlags().Lookup("replace"))
	viper.BindPFlag("strict", packagesSubmitCmd.PersistentFlags().Lookup("strict"))
	viper.BindPFlag("generate-manual", packagesSubmitCmd.PersistentFlags().Lookup("generate-manual"))
	viper.BindPFlag("notes", packagesSubmitCmd.Flags().Lookup("notes"))
	viper.BindPFlag("binary", packagesSubmitCmd.Flags().Lookup("binary"))
	viper.BindPFlag("rver", packagesSubmitCmd.Flags().Lookup("rver"))
	viper.BindPFlag("arch", packagesSubmitCmd.Flags().Lookup("arch"))
	viper.BindPFlag("dist", packagesSubmitCmd.Flags().Lookup("dist"))

	packagesCmd.AddCommand(packagesSubmitCmd)
}

var (
	repository     string
	filePath       string
	strict         bool
	replace        bool
	generateManual bool
	notes          string
	binary         bool
	rVersion       string
	architecture   string
	distribution   string

	packagesSubmitCmd = &cobra.Command{
		Use:   "submit",
		Short: "Submit a package",
		Long:  `Submit a package to RDepot.`,
		RunE: func(cmd *cobra.Command, args []string) error {

			viper.SetEnvPrefix("RDEPOT_PACKAGES_SUBMIT")
			viper.AutomaticEnv()

			repository = viper.GetString("repo")
			filePath = viper.GetString("file")
			replace = viper.GetBool("replace")
			generateManual = viper.GetBool("generate-manual")
			notes = viper.GetString("notes")
			binary = viper.GetBool("binary")
			rVersion = viper.GetString("rver")
			architecture = viper.GetString("arch")
			distribution = viper.GetString("dist")

			if binary {
				if architecture == "" || distribution == "" || rVersion == "" {
					return fmt.Errorf("architecture, distribution and R version need to be specified to submit binary packages")
				}
				generateManual = false
			}

			msg, err := client.SubmitPackage(client.DefaultClient(), Config,
				filePath,
				repository,
				replace,
				generateManual,
				notes,
				binary,
				rVersion,
				architecture,
				distribution)
			if err != nil {
				return err
			}

			fmt.Printf("Package %s: %s\n", filePath, msg)
			return nil
		},
	}
)
