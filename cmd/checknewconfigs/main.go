package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"

	"github.com/osbuild/blueprint/pkg/blueprint"
	"github.com/osbuild/image-builder/internal/common"
	"github.com/osbuild/image-builder/pkg/distro"
	"github.com/osbuild/image-builder/pkg/distro/defs"
	"github.com/osbuild/image-builder/pkg/manifest"
	"github.com/osbuild/image-builder/pkg/manifestgen/manifestmock"
	"github.com/osbuild/image-builder/pkg/rpmmd"
)

const diffpath = "./diff/"

type ConfigMapping struct {
	layers    []string
	distro    string
	arch      string
	imageType string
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
	configMappings := []ConfigMapping{
		{
			layers: []string{
				"distro/fedora.yaml",
				"platform/x86_64-base.yaml",
				"common/customizations-for-disk.yaml",
				"common/cloud-init-services.yaml",
				"common/vm-pt-x86_64.yaml",
				"type/fedora-qcow2.yaml",
			},
			distro:    "fedora-44",
			arch:      "x86_64",
			imageType: "generic-qcow2",
		},
		{
			layers: []string{
				"distro/fedora.yaml",
				"platform/x86_64-base.yaml",
				"common/customizations-for-disk.yaml",
				"common/cloud-init-services.yaml",
				"common/vm-pt-x86_64.yaml",
				// "cloud/ec2.yaml",  // this is probably a bug in our main definitions - the chrony settings aren't set for Fedora
				"type/fedora-ami.yaml",
			},
			distro:    "fedora-44",
			arch:      "x86_64",
			imageType: "ami",
		},
		{
			layers: []string{
				"distro/centos-10.yaml",
				"platform/x86_64-base.yaml",
				"common/customizations-for-disk.yaml",
				"common/cloud-init-services.yaml",
				"common/vm-noboot-x86_64-pt.yaml",
				"common/ec2-x86_64-dracut.yaml",
				"cloud/ec2.yaml",
				"type/el-ami.yaml",
			},
			distro:    "centos-10",
			arch:      "x86_64",
			imageType: "ami",
		},
		{
			layers: []string{
				"distro/centos-10.yaml",
				"platform/aarch64-base.yaml",
				"common/customizations-for-disk.yaml",
				"common/cloud-init-services.yaml",
				"common/vm-noboot-aarch64-pt.yaml",
				"cloud/ec2.yaml",
				"type/el-ami.yaml",
			},
			distro:    "centos-10",
			arch:      "aarch64",
			imageType: "ami",
		},
		{
			layers: []string{
				"distro/centos-10.yaml",
				"distro/centos-10-x86_64.yaml",
				"platform/x86_64-base.yaml",
				"platform/x86_64-iso.yaml",
				"type/image-installer.yaml",
			},
			distro:    "centos-10",
			arch:      "x86_64",
			imageType: "image-installer",
		},
		{
			layers: []string{
				"distro/centos-10.yaml",
				"distro/centos-10-aarch64.yaml",
				"platform/aarch64-base.yaml",
				"platform/aarch64-iso.yaml",
				"type/image-installer.yaml",
			},
			distro:    "centos-10",
			arch:      "aarch64",
			imageType: "image-installer",
		},
		{
			layers: []string{
				"distro/centos-10.yaml",
				"platform/x86_64-base.yaml",
				"common/customizations-for-disk.yaml",
				"common/vm-noboot-x86_64-pt.yaml",
				"type/el-qcow2.yaml",
			},
			distro:    "centos-10",
			arch:      "x86_64",
			imageType: "qcow2",
		},
		{
			layers: []string{
				"distro/centos-10.yaml",
				"platform/aarch64-base.yaml",
				"common/customizations-for-disk.yaml",
				"common/vm-noboot-aarch64-pt.yaml",
				"type/el-qcow2.yaml",
			},
			distro:    "centos-10",
			arch:      "aarch64",
			imageType: "qcow2",
		},
		{
			layers: []string{
				"distro/centos-10.yaml",
				"platform/ppc64le-base.yaml",
				"common/customizations-for-disk.yaml",
				"common/vm-noboot-ppc64le-pt.yaml",
				"type/el-qcow2.yaml",
			},
			distro:    "centos-10",
			arch:      "ppc64le",
			imageType: "qcow2",
		},
		{
			layers: []string{
				"distro/centos-10.yaml",
				"platform/s390x-base.yaml",
				"common/customizations-for-disk.yaml",
				"common/vm-noboot-s390x-pt.yaml",
				"type/el-qcow2.yaml",
			},
			distro:    "centos-10",
			arch:      "s390x",
			imageType: "qcow2",
		},
		{
			layers: []string{
				"distro/centos-10.yaml",
				"type/container.yaml",
			},
			distro:    "centos-10",
			arch:      "x86_64",
			imageType: "container",
		},
		{
			layers: []string{
				"distro/centos-10.yaml",
				"distro/centos-10-x86_64.yaml",
				"platform/x86_64-base.yaml",
				"platform/x86_64-iso.yaml",
				"type/net-installer.yaml",
			},
			distro:    "centos-10",
			arch:      "x86_64",
			imageType: "network-installer",
		},
		{
			layers: []string{
				"distro/fedora.yaml",
				"distro/fedora-44-x86_64.yaml",
				"platform/x86_64-iso.yaml",
				"type/live-installer.yaml",
			},
			distro:    "fedora-44",
			arch:      "x86_64",
			imageType: "live-installer",
		},
		{
			layers: []string{
				"distro/fedora.yaml",
				"platform/x86_64-base.yaml",
				"common/cloud-init-services.yaml",
				"common/iot-pt-x86_64.yaml",
				"type/iot-qcow2.yaml",
			},
			distro:    "fedora-44",
			arch:      "x86_64",
			imageType: "iot-qcow2",
		},
	}

	for _, mapping := range configMappings {
		config, err := defs.Load(mapping.layers...)
		check(err)

		d, err := defs.New(mapping.distro)
		check(err)

		a, err := d.GetArch(mapping.arch)
		check(err)

		it, err := a.GetImageType(mapping.imageType)
		check(err)

		converted, err := defs.ImageTypeFromConfig(config, it)
		check(err)

		basename := fmt.Sprintf("%s-%s-%s", mapping.distro, mapping.arch, mapping.imageType)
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
