package defs

import (
	"encoding/json"
	"math/rand"
	"testing"

	"github.com/osbuild/image-builder/internal/cmdutil"
	"github.com/osbuild/image-builder/pkg/arch"
	"github.com/osbuild/image-builder/pkg/disk"
	"github.com/osbuild/image-builder/pkg/distro"
	"github.com/osbuild/image-builder/pkg/manifest"
	"github.com/osbuild/image-builder/pkg/platform"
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

	p := platform.Data{}
	it := &imageType{}
	opt := distro.ImageOptions{}

	old := manifest.NewOS(buildPipeline, &p, nil)
	old.PartitionTable = pt
	osc, err := osCustomizations(it, rpmmd.PackageSet{}, opt, nil, nil)
	require.NoError(err)
	old.OSCustomizations = osc

	depsolveResult := mockDepsolveResult()
	inp := manifest.Inputs{
		Depsolved: depsolveResult,
	}
	old.SerializeStart(inp)
	oldPipeline, err := old.Serialize()
	require.NoError(err)

	olds, err := json.Marshal(oldPipeline)
	require.NoError(err)

	spec, err := ImageSpecFrom(it)
	require.NoError(err)

	neu := NewOSPipeline(spec)
	neu.build = &buildPipeline
	neu.SerializeStart(inp)
	neuPipeline, err := neu.Serialize()
	require.NoError(err)
	neus, err := json.Marshal(neuPipeline)
	require.NoError(err)

	require.Equal(olds, neus)
}
