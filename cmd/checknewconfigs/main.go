package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/osbuild/blueprint/pkg/blueprint"
	"github.com/osbuild/image-builder/internal/common"
	"github.com/osbuild/image-builder/pkg/bib/osinfo"
	"github.com/osbuild/image-builder/pkg/bootc"
	"github.com/osbuild/image-builder/pkg/distro"
	"github.com/osbuild/image-builder/pkg/distro/defs"
	"github.com/osbuild/image-builder/pkg/manifest"
	"github.com/osbuild/image-builder/pkg/manifestgen/manifestmock"
	"github.com/osbuild/image-builder/pkg/rpmmd"
	"go.yaml.in/yaml/v3"
)

const diffpath = "./diff/"

type ConfigMapping struct {
	Layers    []string `yaml:"layers"`
	Distro    string   `yaml:"distro"`
	Arch      string   `yaml:"arch"`
	ImageType string   `yaml:"imagetype"`
}

func check(err error) {
	if err != nil {
		fmt.Fprintf(os.Stderr, "E: %s\n", err)
		os.Exit(1)
	}
}

func jsonMarshal(thingie any) []byte {
	c, err := json.MarshalIndent(thingie, "", "  ")
	check(err)
	return c
}

func save(data []byte, filename string) {
	os.Remove(filename)
	check(os.WriteFile(filename, data, 0600))
}

func compare(converted, orig manifest.OSBuildManifest, name string) {
	savepath := filepath.Join(diffpath, name)
	os.RemoveAll(savepath)

	fmt.Printf("Checking %s: ", name)
	if slices.Compare(converted, orig) == 0 {
		fmt.Println("OK")
		return
	}

	fmt.Printf("DIFFER -> Saving to %s\n", diffpath)

	os.MkdirAll(savepath, 0700)
	save(jsonMarshal(converted), filepath.Join(savepath, "new.json"))
	save(jsonMarshal(orig), filepath.Join(savepath, "old.json"))
}

func main() {
	var configMappings []ConfigMapping

	fp, err := os.Open("./cmd/checknewconfigs/mapping.yaml")
	check(err)

	decoder := yaml.NewDecoder(fp)
	decoder.KnownFields(true)
	check(decoder.Decode(&configMappings))

	for _, mapping := range configMappings {
		config, err := defs.Load(mapping.Layers...)
		check(err)

		var d distro.Distro
		if mapping.Distro == "bootc" {
			// do special bootc stuff
			info := bootc.Info{
				Imgref:        "example.org/containers/image-builder:layered-definitions",
				ImageID:       "702e8d07f7bed650d7bf7a99e4cfe7dc97eb9432a897c66975dcf383d950ece5",
				Arch:          mapping.Arch,
				DefaultRootFs: "ext4",
				Size:          1073741824,
				OSInfo: &osinfo.Info{
					OSRelease: osinfo.OSRelease{
						ID:        "centos",
						VersionID: "10",
					},
				},
			}
			d, err = defs.NewBootc("bootc", &info)
			check(err)
		} else {
			d, err = defs.New(mapping.Distro)
			check(err)
		}

		a, err := d.GetArch(mapping.Arch)
		check(err)

		it, err := a.GetImageType(mapping.ImageType)
		check(err)

		converted, err := defs.ImageTypeFromConfig(config, it)
		check(err)

		basename := fmt.Sprintf("%s-%s-%s", mapping.Distro, mapping.Arch, mapping.ImageType)
		compare(doManifest(converted), doManifest(it), basename)
	}
}

func doManifest(imgType distro.ImageType) manifest.OSBuildManifest {
	options := distro.ImageOptions{}
	bp := new(blueprint.Blueprint)
	repos := []rpmmd.RepoConfig{
		{
			Name:     "example",
			BaseURLs: []string{"https://example.org/repo"},
		},
	}

	if strings.Contains(imgType.Name(), "simplified") {
		bp.Customizations = &blueprint.Customizations{
			InstallationDevice: "/dev/null",
		}
	}

	mf, _, err := imgType.Manifest(bp, options, repos, common.ToPtr(int64(99)))
	check(err)

	archName := imgType.Arch().Name()
	depsolvedSets, err := manifestmock.Depsolve(common.Must(mf.GetPackageSetChains()), archName, nil, false)
	check(err)
	containerSpecs := manifestmock.ResolveContainers(mf.GetContainerSourceSpecs())
	commitSpecs := manifestmock.ResolveCommits(mf.GetOSTreeSourceSpecs())
	flatpakSpecs := manifestmock.ResolveFlatpaks(mf.GetFlatpakSourceSpecs())
	mfs, err := mf.Serialize(depsolvedSets, containerSpecs, commitSpecs, flatpakSpecs, nil)
	check(err)
	return mfs
}
