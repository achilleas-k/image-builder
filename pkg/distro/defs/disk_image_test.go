package defs

import (
	"encoding/json"
	"math/rand"
	"testing"

	"github.com/osbuild/blueprint/pkg/blueprint"
	"github.com/osbuild/image-builder/internal/cmdutil"
	"github.com/osbuild/image-builder/pkg/arch"
	"github.com/osbuild/image-builder/pkg/disk"
	"github.com/osbuild/image-builder/pkg/distro"
	"github.com/osbuild/image-builder/pkg/manifest"
	"github.com/osbuild/image-builder/pkg/rpmmd"
	"github.com/osbuild/image-builder/pkg/runner"
	"github.com/stretchr/testify/require"
)

func TestDiskImage(t *testing.T) {
	// 1. Prepare all the inputs required to initialise and serialize an OS pipeline.
	// 2. Prepare the same input data as an ImageSpec, using ImageSpecFrom, and initialise and serialize a new OS pipeline (from ImageSpec).
	// 3. Serialize both pipelines with mocked depsolve results and compare.

	require := require.New(t)

	mf := manifest.New()
	r := runner.RunnerConf{
		Name: "org.osbuild.fedora44",
	}
	opts := manifest.BuildOptions{}
	buildPipeline := manifest.NewBuild(&mf, &r, nil, &opts)

	ptOptions := disk.CustomPartitionTableOptions{
		PartitionTableType: 0,
		BootMode:           0,
		DefaultFSType:      disk.FS_EXT4,
		RequiredMinSizes:   nil,
		Architecture:       arch.ARCH_X86_64,
		ESPSize:            0,
	}
	seed, err := cmdutil.NewRNGSeed()
	require.NoError(err)

	source := rand.NewSource(seed)
	/* #nosec G404 */
	rng := rand.New(source)
	pt, err := disk.NewCustomPartitionTable(nil, &ptOptions, nil, rng)
	require.NoError(err)

	// initialise a full distribution because constructing a full
	// distro->arch->imageType mapping is a PITA
	fedora, err := New("fedora-44")
	require.NoError(err)
	x86, err := fedora.GetArch("x86_64")
	require.NoError(err)
	qcow2if, err := x86.GetImageType("qcow2")
	require.NoError(err)

	qcow2 := qcow2if.(*imageType) // should be fine
	require.NotNil(qcow2, "ImageType conversion failed (probably)")

	opt := distro.ImageOptions{}
	bp := blueprint.Blueprint{
		Customizations: &blueprint.Customizations{},
	}

	old := manifest.NewOS(buildPipeline, qcow2.platform, nil)
	old.PartitionTable = pt
	osc, err := osCustomizations(qcow2, rpmmd.PackageSet{}, opt, nil, &bp)
	require.NoError(err)
	old.OSCustomizations = osc

	depsolveResult := mockDepsolveResult()
	inp := manifest.Inputs{
		Depsolved: depsolveResult,
	}
	old.SerializeStart(inp)
	oldPipeline, err := old.Serialize()
	require.NoError(err)

	spec, err := ImageSpecFrom(qcow2)
	require.NoError(err)

	neu := NewOSPipeline(spec)
	neu.build = &buildPipeline
	neu.SerializeStart(inp)
	neuPipeline, err := neu.Serialize()
	require.NoError(err)

	// indenting and stringifying makes the failure diff easier to read
	olds, err := json.MarshalIndent(oldPipeline, "", "  ")
	require.NoError(err)
	neus, err := json.MarshalIndent(neuPipeline, "", "  ")
	require.NoError(err)
	require.Equal(string(olds), string(neus))
}
