package defs

import (
	"encoding/json"
	"fmt"
	"slices"

	"github.com/osbuild/image-builder/internal/common"
	"github.com/osbuild/image-builder/pkg/container"
	"github.com/osbuild/image-builder/pkg/depsolvednf"
	"github.com/osbuild/image-builder/pkg/flatpak"
	"github.com/osbuild/image-builder/pkg/manifest"
	"github.com/osbuild/image-builder/pkg/osbuild"
	"github.com/osbuild/image-builder/pkg/ostree"
	"github.com/osbuild/image-builder/pkg/platform"
	"github.com/osbuild/image-builder/pkg/rpmmd"
	"github.com/osbuild/image-builder/pkg/runner"
)

func diskPipelinesFromSpec(spec ImageSpec) (manifest.Manifest, error) {

	mf := manifest.New()
	r := runner.RunnerConf{
		Name: "org.osbuild.fedora44",
	}
	opts := manifest.BuildOptions{}
	buildPipeline := manifest.NewBuild(&mf, &r, nil, &opts)

	p := platform.Data{}
	osPipeline := manifest.NewOS(buildPipeline, &p, nil)
	osPipeline.PartitionTable = &spec.Partitioning.PartitionTable // TODO: clone the PT
	osPipeline.OSCustomizations = manifest.OSCustomizations{
		Firewall: &osbuild.FirewallStageOptions{
			Ports:           []string{"22/tcp", "53/udp"},
			EnabledServices: []string{"cockpit"},
		},
	}

	newOsPipeline := NewOSPipeline(spec)
	newOsPipeline.build = &buildPipeline
	mf.AddPipeline(&newOsPipeline)

	rawImagePipeline := manifest.NewRawImage(buildPipeline, osPipeline, manifest.NewDiskCustomizations())

	qcow2Pipeline := manifest.NewQCOW2(buildPipeline, rawImagePipeline)
	_ = qcow2Pipeline

	return mf, nil
}

type NewOS struct {
	manifest *manifest.Manifest
	build    *manifest.Build
	spec     ImageSpec
}

func NewOSPipeline(spec ImageSpec) NewOS {
	p := NewOS{
		spec: spec,
	}
	return p
}

// Name of the pipeline.
func (p NewOS) Name() string {
	return "os"
}

// Checkpoint this pipeline when osbuild is called.
func (p NewOS) Checkpoint() {
	panic("not implemented") // TODO: Implement
}

// BuildPipeline returns a reference to the pipeline that creates the build
// root for this pipeline. For build pipelines, it should return nil.
func (p NewOS) BuildPipeline() manifest.Build {
	return *p.build
}

// Manifest returns a reference to the Manifest which this Pipeline belongs to.
func (p NewOS) Manifest() *manifest.Manifest {
	return nil
}

func (p *NewOS) SetManifest(m *manifest.Manifest) {
	p.manifest = m
}

func (p NewOS) GetCheckpoint() bool {
	panic("not implemented") // TODO: Implement
}

func (p NewOS) GetExport() bool {
	panic("not implemented") // TODO: Implement
}

// GetBuildPackages returns the list of packages required for the pipeline
// at build time.
func (p NewOS) GetBuildPackages(_ manifest.Distro) ([]string, error) {
	panic("not implemented") // TODO: Implement
}

// GetPackageSetChain returns the list of package names to be required by
// the pipeline. Each set should be depsolved sequentially to resolve
// dependencies and full package specs. See the depsolvednf package for more
// details.
func (p NewOS) GetPackageSetChain(_ manifest.Distro) ([]rpmmd.PackageSet, error) {
	panic("not implemented") // TODO: Implement
}

// GetContainerSources returns the list of containers sources to be resolved and
// embedded by the pipeline. Each source should be resolved to its full
// Spec. See the container package for more details.
func (p NewOS) GetContainerSources() []container.SourceSpec {
	panic("not implemented") // TODO: Implement
}

// GetOSTreeCommitSources returns the list of ostree commit sources to be
// resolved and added to the pipeline. Each source should be resolved to
// its full Spec. See the ostree package for more details.
func (p NewOS) GetOSTreeCommitSources() []ostree.SourceSpec {
	panic("not implemented") // TODO: Implement
}

// GetFlatpakSources returns the list of flatpak sources to be resolved and
// embedded by the pipeline. Each source should be resolved to its full
// Spec. See the flatpak package for more details.
func (p NewOS) GetFlatpakSources() []flatpak.SourceSpec {
	panic("not implemented") // TODO: Implement
}

func (p NewOS) SerializeStart(_ manifest.Inputs) error {
	return nil
}

func (p NewOS) SerializeEnd() {
}

func mockDepsolveResult() depsolvednf.DepsolveResult {
	repo := rpmmd.RepoConfig{
		Id:       "fedora",
		Name:     "fedora",
		BaseURLs: []string{"https://fedora"},
	}
	return depsolvednf.DepsolveResult{
		Transactions: []rpmmd.PackageList{
			{
				rpmmd.Package{
					Name:    "osbuild",
					Version: "422",
					Repo:    &repo,
					Checksum: rpmmd.Checksum{
						Type:  "sha256",
						Value: "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
					},
					RemoteLocations: []string{"https://example.org/repo/packages/osbuild.rpm"},
				},
				rpmmd.Package{
					Name:    "image-builder",
					Version: "42",
					Repo:    &repo,
					Checksum: rpmmd.Checksum{
						Type:  "sha256",
						Value: "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb",
					},
					RemoteLocations: []string{"https://example.org/repo/packages/image-builder.rpm"},
				},
			},
		},
		Modules: []rpmmd.ModuleSpec{},
		Repos:   []rpmmd.RepoConfig{repo},
		Solver:  "",
	}
}

func (p NewOS) Serialize() (osbuild.Pipeline, error) {
	pipeline := osbuild.Pipeline{
		Name:  p.Name(),
		Build: "name:" + p.BuildPipeline().Name(),
	}

	rpmStages, err := osbuild.GenRPMStagesFromTransactions(mockDepsolveResult().Transactions, nil)
	if err != nil {
		return osbuild.Pipeline{}, err
	}
	pipeline.AddStages(rpmStages...)

	spec := p.spec
	for _, macro := range spec.System.RPM.Macros {
		options := osbuild.RPMMacrosStageOptions{
			Filename: macro.Filename,
			Macros: osbuild.RPMMacros{
				InstallLangs: macro.Macros.InstallLangs,
			},
		}
		pipeline.AddStage(osbuild.NewRPMMacrosStage(&options))
	}

	nobls := false // TODO: add the NoBLS option to the spec
	if !nobls {
		pt := spec.Partitioning.PartitionTable

		fixBLSOptions := &osbuild.FixBLSStageOptions{}

		bootRoot := "/boot"
		if pt.FindMountableOnPlain(bootRoot) != nil {
			// If the bootRoot is on a separate partition, the prefix for the BLS stage must be "" as
			// the bootloader looks relative to the partition this is the case no matter if the bootRoot
			// is the ESP or the XBOOTLDR
			fixBLSOptions.Prefix = common.ToPtr("")
		}

		// When the bootloader is systemd we need to do the same dance to find the boot root that
		// was used previously
		bootloader, err := platform.FromString(spec.Bootloader)
		if err != nil {
			return osbuild.Pipeline{}, err
		}
		if bootloader == platform.BOOTLOADER_SYSTEMD {
			fixBLSOptions.RequireBootPrefix = common.ToPtr(false)
		}
		pipeline.AddStage(osbuild.NewFixBLSStage(fixBLSOptions))
	}

	if spec.System.Locale != "" {
		pipeline.AddStage(osbuild.NewLocaleStage(&osbuild.LocaleStageOptions{Language: spec.System.Locale}))
	}

	// TODO: implement Unset() methods on ImageSpec types that returns True if all (or just some required) properties are unset / empty values
	if !spec.System.Keyboard.Unset() {
		keymapOptions := &osbuild.KeymapStageOptions{Keymap: spec.System.Keyboard.Keymap}
		if len(spec.System.Keyboard.Layouts) > 0 {
			keymapOptions.X11Keymap = &osbuild.X11KeymapOptions{Layouts: spec.System.Keyboard.Layouts}
		}
		pipeline.AddStage(osbuild.NewKeymapStage(keymapOptions))
	}

	if spec.System.Hostname != "" {
		pipeline.AddStage(osbuild.NewHostnameStage(&osbuild.HostnameStageOptions{Hostname: spec.System.Hostname}))
	}

	time := spec.System.Time
	if time.Timezone != "" {
		pipeline.AddStage(osbuild.NewTimezoneStage(&osbuild.TimezoneStageOptions{Zone: spec.System.Time.Timezone}))
	}

	if len(time.NTPServers) != 0 || time.LeapsecTz != nil {
		servers := make([]osbuild.ChronyConfigServer, len(time.NTPServers))
		for idx, srv := range time.NTPServers {
			servers[idx] = osbuild.ChronyConfigServer{
				Hostname: srv.Hostname,
				Minpoll:  srv.Minpoll,
				Maxpoll:  srv.Maxpoll,
				Iburst:   srv.Iburst,
				Prefer:   srv.Prefer,
			}
		}
		chronyOptions := osbuild.ChronyStageOptions{
			Servers:   servers,
			LeapsecTz: spec.System.Time.LeapsecTz,
		}
		pipeline.AddStage(osbuild.NewChronyStage(&chronyOptions))
	}

	// TODO: add groups and users to spec
	// if len(spec.System.Groups) > 0 {
	// 	pipeline.AddStage(osbuild.GenGroupsStage(...))
	// }

	if spec.System.RootUser.Lock {
		pipeline.AddStage(osbuild.NewUsersStage(osbuild.NewUsersStageOptionsForLockedRoot()))
	}

	// if len(spec.System.Users) > 0 {
	// 	if p.OSTreeRef != "" {
	// 		// for ostree, writing the key during user creation is
	// 		// redundant and can cause issues so create users without keys
	// 		// and write them on first boot
	// 		usersStageSansKeys, err := osbuild.GenUsersStage(...)
	// 		if err != nil {
	// 			// TODO: move encryption into weldr
	// 			return osbuild.Pipeline{}, fmt.Errorf("password encryption failed")
	// 		}
	// 		pipeline.AddStage(usersStageSansKeys)
	// 		pipeline.AddStage(osbuild.NewFirstBootStage(...))
	// 	} else {
	// 		usersStage, err := osbuild.GenUsersStage(...)
	// 		if err != nil {
	// 			// TODO: move encryption into weldr
	// 			return osbuild.Pipeline{}, fmt.Errorf("password encryption failed")
	// 		}
	// 		pipeline.AddStage(usersStage)
	// 	}
	// }

	if fw := spec.System.Network.Firewall; !fw.Unset() {
		stageOptions := osbuild.FirewallStageOptions{
			Ports:            slices.Clone(fw.Ports),
			EnabledServices:  slices.Clone(fw.EnabledServices),
			DisabledServices: slices.Clone(fw.DisabledServices),
			DefaultZone:      fw.DefaultZone,
		}
		if len(fw.Zones) > 0 {
			stageOptions.Zones = make([]osbuild.FirewallZone, len(fw.Zones))
			for idx, zone := range fw.Zones {
				stageOptions.Zones[idx] = osbuild.FirewallZone{
					Name:    zone.Name,
					Sources: slices.Clone(zone.Sources),
				}
			}
		}
		pipeline.AddStage(osbuild.NewFirewallStage(&stageOptions))
	}

	if sysconfigOptions := makeSysconfigOptions(spec); sysconfigOptions != nil {
		pipeline.AddStage(osbuild.NewSysconfigStage(sysconfigOptions))
	}

	for _, config := range spec.System.Systemd.Logind.Configs {
		// generate one stage for each logind drop-in
		options := osbuild.SystemdLogindStageOptions{
			Filename: config.Filename,
			Config: osbuild.SystemdLogindConfigDropin{
				Login: osbuild.SystemdLogindConfigLoginSection{
					NAutoVTs:  config.Config.NAutoVTs,
					ReserveVT: config.Config.ReserveVT,
				},
			},
		}
		pipeline.AddStage(osbuild.NewSystemdLogindStage(&options))
	}

	for _, cicfg := range spec.System.CloudInit {
		config := cicfg.Config
		// generate one stage for each cloud-init config
		options := osbuild.CloudInitStageOptions{
			Filename: cicfg.Filename,
			Config: osbuild.CloudInitConfigFile{
				DatasourceList: config.DatasourceList,
			},
		}

		if defaultUserName := config.SystemInfo.DefaultUser.Name; defaultUserName != "" {
			options.Config.SystemInfo = &osbuild.CloudInitConfigSystemInfo{
				DefaultUser: &osbuild.CloudInitConfigDefaultUser{
					Name: defaultUserName,
				},
			}
		}
		pipeline.AddStage(osbuild.NewCloudInitStage(&options))
	}

	for _, mpcfg := range spec.System.Modprobe {
		options := osbuild.ModprobeStageOptions{
			Filename: mpcfg.Filename,
		}
		for _, cmdcfg := range mpcfg.Commands {
			var cmdOptions osbuild.ModprobeConfigCmd
			switch cmdcfg.Command {
			case "blacklist":
				cmdOptions = osbuild.NewModprobeConfigCmdBlacklist(cmdcfg.ModuleName)
			case "install":
				cmdOptions = osbuild.NewModprobeConfigCmdInstall(cmdcfg.ModuleName, cmdcfg.Cmdline)
			default:
				return osbuild.Pipeline{}, fmt.Errorf("unhandled or unknown modprobe command: %s", cmdcfg.Command)
			}
			options.Commands = append(options.Commands, cmdOptions)
		}
		pipeline.AddStage(osbuild.NewModprobeStage(&options))
	}

	for _, dropin := range spec.System.Systemd.Dropins {
		options := osbuild.SystemdUnitStageOptions{
			Unit:   dropin.Unit,
			Dropin: dropin.Dropin,
			Config: osbuild.SystemdServiceUnitDropin{},
		}
		switch dropin.Type {
		case "system":
			options.UnitType = osbuild.SystemUnitType
		case "global":
			options.UnitType = osbuild.GlobalUnitType
		default:
			return osbuild.Pipeline{}, fmt.Errorf("unknown systemd unit type %q", dropin.Type)
		}

		if service := dropin.Config.Service; !service.Unset() {
			options.Config.Service = &osbuild.SystemdUnitServiceSection{
				EnvironmentFile: slices.Clone(service.EnvironmentFile),
			}

			if len(service.Environment) > 0 {
				options.Config.Service.Environment = make([]osbuild.EnvironmentVariable, len(service.Environment))
				for idx, kv := range service.Environment {
					options.Config.Service.Environment[idx] = osbuild.EnvironmentVariable{
						Key:   kv.Key,
						Value: kv.Value,
					}
				}
			}
		}

		if unit := dropin.Config.Unit; !unit.Unset() {
			options.Config.Unit = &osbuild.SystemdUnitSection{
				FileExists: unit.ConditionPathExists,
			}
		}

		pipeline.AddStage(osbuild.NewSystemdUnitStage(&options))
	}

	if !spec.System.Systemd.Services.Unset() || spec.System.Systemd.DefaultTarget != "" {
		services := spec.System.Systemd.Services
		pipeline.AddStage(osbuild.NewSystemdStage(&osbuild.SystemdStageOptions{
			EnabledServices:  slices.Clone(services.Enable),
			DisabledServices: slices.Clone(services.Disable),
			MaskedServices:   slices.Clone(services.Mask),
			DefaultTarget:    spec.System.Systemd.DefaultTarget,
		}))
	}

	if presets := spec.System.Systemd.Presets; len(presets) > 0 {
		options := make([]osbuild.Preset, len(presets))
		for idx, preset := range presets {
			options[idx] = osbuild.Preset{
				Name: preset.Name,
				// TODO: verify string, perhaps using an string-to-enum function for osbuild.Preset
				State: osbuild.PresetState(preset.State),
			}
		}
		pipeline.AddStage(osbuild.NewSystemdPresetStage(&osbuild.SystemdPresetStageOptions{
			Presets: options,
		}))
	}

	if machineIDfirstBoot := spec.System.Systemd.MachineID.FirstBoot; machineIDfirstBoot != "" {
		pipeline.AddStage(osbuild.NewMachineIdStage(&osbuild.MachineIdStageOptions{
			// TODO: verify string, perhaps using an string-to-enum function for osbuild.MachineIdFirstBoot
			FirstBoot: osbuild.MachineIdFirstBoot(machineIDfirstBoot),
		}))
	}

	if !spec.System.Security.SELinux.Disabled {
		// TODO: the ImageSpec needs to change to support configuring the
		// policy or even the file contexts path directly.
		// The handling here represents two steps in the original OS pipeline
		// generator:
		// 1. When NoSELinux is false or unset in ImageConfig,
		//    OSCustomizations.SELinux is set to "targeted" (handled in
		//    the osCustomizations() function).
		// 2. When OSCustomizations.SELinux is set, the string is used to
		//    construct the path to the file contexts based on the policy
		//    name ("targeted").

		// NOTE: this stage should always be last (in this pipeline)
		pipeline.AddStage(osbuild.NewSELinuxStage(&osbuild.SELinuxStageOptions{
			FileContexts: "etc/selinux/targeted/contexts/files/file_contexts",
		}))
	}

	for _, dracutcfg := range spec.System.Init.Dracut {
		options := osbuild.DracutConfStageOptions{
			Filename: dracutcfg.Filename,
			Config: osbuild.DracutConfigFile{
				AddModules: dracutcfg.Config.AddModules,
				AddDrivers: dracutcfg.Config.AddDrivers,
			},
		}
		pipeline = prependStage(pipeline, osbuild.NewDracutConfStage(&options))

	}

	fstabOptions, err := osbuild.NewFSTabStageOptions(&spec.Partitioning.PartitionTable)
	if err != nil {
		return osbuild.Pipeline{}, err
	}
	pipeline.AddStage(osbuild.NewFSTabStage(fstabOptions))

	return pipeline, nil
}

// GetPackageSpecs returns the list of specifications for packages that
// will be installed to the pipeline tree.
func (p NewOS) GetPackageSpecs() rpmmd.PackageList {
	return nil
}

// GetContainerSpecs returns the list of specifications for the containers
// that will be installed to the pipeline tree.
func (p NewOS) GetContainerSpecs() []container.Spec {
	return nil
}

// GetOSTreeCommits returns the list of specifications for the commits
// required by the pipeline.
func (p NewOS) GetOSTreeCommits() []ostree.CommitSpec {
	return nil
}

// GetInline returns the list of inlined data content that will be used to
// embed files in the pipeline tree.
func (p NewOS) GetInline() []string {
	return nil
}

// GetFlatpakSpecs returns the list of specifications for the flatpaks
// that will be installed to the pipeline tree.
func (p NewOS) GetFlatpakSpecs() []flatpak.Spec {
	return nil
}

// files generated from url references
func (p NewOS) FileRefs() ([]string, error) {
	return nil, nil
}
func PrintDiskImage(spec ImageSpec) {
	mf, err := diskPipelinesFromSpec(spec)
	if err != nil {
		panic(err)
	}

	depsolveResult := mockDepsolveResult()
	sets := map[string]depsolvednf.DepsolveResult{
		"os":     depsolveResult,
		"new-os": depsolveResult,
	}
	mfs, err := mf.Serialize(sets, nil, nil, nil, nil)
	if err != nil {
		panic(err)
	}

	b, err := json.MarshalIndent(mfs, "", "  ")
	if err != nil {
		panic(err)
	}
	fmt.Println(string(b))
}

// Adaptation of ImageConfig.SysconfigStageOptions()
func makeSysconfigOptions(spec ImageSpec) *osbuild.SysconfigStageOptions {
	var opts *osbuild.SysconfigStageOptions

	initOpts := func() {
		if opts == nil {
			opts = &osbuild.SysconfigStageOptions{}
		}
	}

	defaultKernel := spec.System.DefaultKernel
	updateDefaultKernel := spec.System.UpdateDefaultKernel
	if defaultKernel != "" || updateDefaultKernel {
		initOpts()
		opts.Kernel = &osbuild.SysconfigKernelOptions{
			DefaultKernel: defaultKernel,
			UpdateDefault: updateDefaultKernel,
		}
	}

	network := spec.System.Network
	if network.Enabled || network.NoZeroConf {
		initOpts()
		opts.Network = &osbuild.SysconfigNetworkOptions{
			Networking: network.Enabled,
			NoZeroConf: network.NoZeroConf,
		}
	}

	// TODO: add default network scripts to ImageSpec (or the Ifcfg file options directly?)
	return opts
}

// copied from pkg/manifest/os.go
func prependStage(pipeline osbuild.Pipeline, stage *osbuild.Stage) osbuild.Pipeline {
	pipeline.Stages = append([]*osbuild.Stage{stage}, pipeline.Stages...)
	return pipeline
}
