package defs

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"

	"github.com/osbuild/image-builder/internal/common"
	"github.com/osbuild/image-builder/pkg/arch"
	"github.com/osbuild/image-builder/pkg/customizations/fsnode"
	"github.com/osbuild/image-builder/pkg/customizations/oci"
	"github.com/osbuild/image-builder/pkg/customizations/ostreeserver"
	"github.com/osbuild/image-builder/pkg/datasizes"
	"github.com/osbuild/image-builder/pkg/disk"
	"github.com/osbuild/image-builder/pkg/distro"
	"github.com/osbuild/image-builder/pkg/manifest"
	"github.com/osbuild/image-builder/pkg/osbuild"
	"github.com/osbuild/image-builder/pkg/platform"
	"github.com/osbuild/image-builder/pkg/rpmmd"
	"go.yaml.in/yaml/v3"
)

type BuildConfig struct {
	Names        []string           `yaml:"names,omitempty"`
	Filename     string             `yaml:"filename,omitempty"`
	MIMEType     string             `yaml:"mime_type,omitempty"`
	Bootable     bool               `yaml:"bootable,omitempty"`
	DefaultSize  datasizes.Size     `yaml:"default_size,omitempty"`
	Exports      []string           `yaml:"exports,omitempty"`
	Compression  string             `yaml:"compression,omitempty"` // Does this belong under a section?
	Blueprint    BlueprintConfig    `yaml:"blueprint,omitempty"`
	Content      ContentConfig      `yaml:"content,omitempty"`
	System       SystemConfig       `yaml:"system,omitempty"`
	ISO          ISOConfig          `yaml:"iso,omitempty"`
	Installer    InstallerConfig    `yaml:"installer,omitempty"`
	Partitioning PartitioningConfig `yaml:"partitioning,omitempty"`

	DistributionName string `yaml:"distribution_name"`
	Depsolver        string `yaml:"depsolver"`
	PackageManager   string `yaml:"package_manager"`
	UEFIVendor       string `yaml:"uefi_vendor"`

	Architecture string `yaml:"architecture"`
	Bootloader   string `yaml:"bootloader"`

	FunctionName string `yaml:"function,omitempty"`
}

type BlueprintConfig struct {
	SupportedOptions []string `yaml:"supported_options,omitempty"`
}

type ContentConfig struct {
	RPMs   RPMsConfig         `yaml:"rpms,omitempty"`
	OSTree OSTreeCommitConfig `yaml:"ostree,omitempty"`
	Files  []*fsnode.File     `yaml:"files,omitempty"`
}

type RPMsConfig struct {
	Options RPMsOptionsConfig           `yaml:"options,omitempty"`
	Sets    map[string]rpmmd.PackageSet `yaml:"sets,omitempty"`
}

type RPMsOptionsConfig struct {
	InstallWeakDeps bool     `yaml:"install_weak_deps,omitempty"`
	InstallLangs    []string `yaml:"install_langs,omitempty"`
	ExcludeDocs     bool     `yaml:"exclude_docs,omitempty"`
}

type OSTreeCommitConfig struct {
	Name       string `yaml:"name,omitempty"`
	RemoteName string `yaml:"remote_name,omitempty"`
	Ref        string `yaml:"ref,omitempty"`
	URL        string `yaml:"url,omitempty"`
}

type SystemConfig struct {
	KernelOptions       []string         `yaml:"kernel_options,omitempty"`
	Locale              string           `yaml:"locale,omitempty"`
	DefaultKernel       string           `yaml:"default_kernel,omitempty"`
	UpdateDefaultKernel bool             `yaml:"update_default_kernel,omitempty"`
	Hostname            string           `yaml:"hostname,omitempty"`
	Systemd             SystemdConfig    `yaml:"systemd,omitempty"`
	Init                InitConfig       `yaml:"init,omitempty"`
	Keyboard            KeyboardConfig   `yaml:"keyboard,omitempty"`
	Time                TimeConfig       `yaml:"time,omitempty"`
	Modprobe            ModprobeConfigs  `yaml:"modprobe,omitempty"`
	Network             NetworkConfig    `yaml:"network,omitempty"`
	CloudInit           CloudInitConfigs `yaml:"cloud_init,omitempty"`
	Sshd                SshdConfig       `yaml:"sshd,omitempty"`
	Security            SecurityConfig   `yaml:"security,omitempty"`
	RPM                 RPMConfig        `yaml:"rpm,omitempty"`
	Ignition            IgnitionConfig   `yaml:"ignition,omitempty"`
	RootUser            RootUserConfig   `yaml:"root_user,omitempty"`
	OSTree              OSTreeConfig     `yaml:"ostree,omitempty"`
	Bootupd             BootupdConfig    `yaml:"bootupd,omitempty"` // NOTE: move under bootloader?

	// NOTE: the following options, ostree_server and oci, need a lot of work
	// to be a bit more generic
	OSTreeServer OSTreeServerConfig `yaml:"ostree_server,omitempty"`
	OCI          OCIConfig          `yaml:"oci,omitempty"`
}

type PartitioningConfig struct {
	RequiredPartitionSizes map[string]datasizes.Size `yaml:"required_partition_sizes,omitempty"`
	PartitionTable         disk.PartitionTable       `yaml:"partition_table,omitempty"`
}

type Partition struct {
	Size        string         `yaml:"size,omitempty"`
	Bootable    bool           `yaml:"bootable,omitempty"`
	Type        string         `yaml:"type,omitempty"`
	PayloadType string         `yaml:"payload_type,omitempty"`
	Payload     *PayloadConfig `yaml:"payload,omitempty"`
}

type PayloadConfig struct {
	Type         string `yaml:"type,omitempty"`
	Mountpoint   string `yaml:"mountpoint,omitempty"`
	Label        string `yaml:"label,omitempty"`
	FstabOptions string `yaml:"fstab_options,omitempty"`
	FstabFreq    int    `yaml:"fstab_freq"`
	FstabPassno  int    `yaml:"fstab_passno"`
}

type SystemdConfig struct {
	DefaultTarget string          `yaml:"default_target,omitempty"`
	MachineID     MachineIDConfig `yaml:"machine_id,omitempty"`
	Services      SystemdServices `yaml:"services,omitempty"`
	Logind        SystemdLogind   `yaml:"logind,omitempty"`
	Dropins       SystemdDropins  `yaml:"dropins,omitempty"`
	Presets       SystemdPresets  `yaml:"presets,omitempty"`
}

type MachineIDConfig struct {
	FirstBoot string `yaml:"first_boot,omitempty"`
}

type SystemdServices struct {
	Enable  []string `yaml:"enable,omitempty"`
	Disable []string `yaml:"disable,omitempty"`
	Mask    []string `yaml:"mask,omitempty"`
}

type SystemdLogind struct {
	Configs SystemdLogindDropins `yaml:"configs,omitempty"`
}

type SystemdLogindDropins []SystemdLogindDropin

func (dropins SystemdLogindDropins) stageOptions() []*osbuild.SystemdLogindStageOptions {
	if len(dropins) == 0 {
		return nil
	}

	options := make([]*osbuild.SystemdLogindStageOptions, len(dropins))
	for idx, dropin := range dropins {
		options[idx] = &osbuild.SystemdLogindStageOptions{
			Filename: dropin.Filename,
			Config: osbuild.SystemdLogindConfigDropin{
				Login: osbuild.SystemdLogindConfigLoginSection{
					NAutoVTs:  dropin.Config.NAutoVTs,
					ReserveVT: dropin.Config.ReserveVT,
				},
			},
		}
	}
	return options
}

type SystemdLogindDropin struct {
	Filename string       `yaml:"filename,omitempty"`
	Config   LogindConfig `yaml:"config,omitempty"`
}

type LogindConfig struct {
	NAutoVTs  *int `yaml:"NAutoVTs,omitempty"`
	ReserveVT *int `yaml:"ReserveVT,omitempty"`
}

type InitConfig struct {
	Dracut Dracuts `yaml:"dracut,omitempty"`
}

type Dracuts []Dracut

type Dracut struct {
	Filename string       `yaml:"filename,omitempty"`
	Config   DracutConfig `yaml:"config,omitempty"`
}

type DracutConfig struct {
	AddDrivers []string `yaml:"add_drivers,omitempty"`
	AddModules []string `yaml:"add_modules,omitempty"`
}

func (dracuts Dracuts) stageOptions() []*osbuild.DracutConfStageOptions {
	options := make([]*osbuild.DracutConfStageOptions, len(dracuts))
	for idx, dracut := range dracuts {
		options[idx] = &osbuild.DracutConfStageOptions{
			Filename: dracut.Filename,
			Config: osbuild.DracutConfigFile{
				Compress:       "",
				Modules:        []string{},
				AddModules:     dracut.Config.AddModules,
				OmitModules:    []string{},
				Drivers:        []string{},
				AddDrivers:     dracut.Config.AddDrivers,
				ForceDrivers:   []string{},
				Filesystems:    []string{},
				Install:        []string{},
				EarlyMicrocode: nil,
				Reproducible:   nil,
			},
		}
	}

	return options
}

type LoraxConfig struct {
	TemplatePackage string                            `yaml:"template_package,omitempty"`
	Templates       []manifest.InstallerLoraxTemplate `yaml:"templates,omitempty"`

	LogosPackage   string `yaml:"logos_package,omitempty"`
	ReleasePackage string `yaml:"release_package,omitempty"`
}

type KeyboardConfig struct {
	Keymap  string   `yaml:"keymap,omitempty"`
	Layouts []string `yaml:"layouts,omitempty"`
}

func (keyboard KeyboardConfig) stageOptions() *osbuild.KeymapStageOptions {
	if len(keyboard.Layouts) == 0 && keyboard.Keymap == "" {
		return nil
	}
	options := &osbuild.KeymapStageOptions{
		Keymap: keyboard.Keymap,
	}

	if len(keyboard.Layouts) > 0 {
		options.X11Keymap = &osbuild.X11KeymapOptions{
			Layouts: keyboard.Layouts,
		}
	}

	return options
}

type TimeConfig struct {
	Timezone   string     `yaml:"timezone,omitempty"`
	NTPServers NTPServers `yaml:"ntp_servers,omitempty"`
	LeapsecTz  *string    `yaml:"leapsectz,omitempty"`
}

func (time TimeConfig) chronyStageOptions() *osbuild.ChronyStageOptions {
	if len(time.NTPServers) == 0 && time.LeapsecTz == nil {
		return nil
	}

	return &osbuild.ChronyStageOptions{
		Servers:   time.NTPServers.stageOptions(),
		LeapsecTz: time.LeapsecTz,
	}
}

type NTPServers []NTPServer

type NTPServer struct {
	Hostname string `yaml:"hostname,omitempty"`
	Minpoll  *int   `yaml:"minpoll,omitempty"`
	Maxpoll  *int   `yaml:"maxpoll,omitempty"`
	Iburst   *bool  `yaml:"iburst,omitempty"`
	Prefer   *bool  `yaml:"prefer,omitempty"`
}

type ModprobeConfigs []ModprobeConfig

func (configs ModprobeConfigs) stageOptions() []*osbuild.ModprobeStageOptions {
	options := make([]*osbuild.ModprobeStageOptions, len(configs))
	for idx, config := range configs {
		options[idx] = config.stageOptions()
	}
	return options
}

type ModprobeConfig struct {
	Filename string           `yaml:"filename,omitempty"`
	Commands ModprobeCommands `yaml:"commands,omitempty"`
}

func (config ModprobeConfig) stageOptions() *osbuild.ModprobeStageOptions {
	return &osbuild.ModprobeStageOptions{
		Filename: config.Filename,
		Commands: config.Commands.stageOptions(),
	}
}

type ModprobeCommands []ModprobeCommand

func (commands ModprobeCommands) stageOptions() osbuild.ModprobeConfigCmdList {
	options := make([]osbuild.ModprobeConfigCmd, len(commands))

	for idx, command := range commands {
		var cmdOptions osbuild.ModprobeConfigCmd
		switch command.Command {
		case "blacklist":
			cmdOptions = osbuild.NewModprobeConfigCmdBlacklist(command.ModuleName)
		case "install":
			cmdOptions = osbuild.NewModprobeConfigCmdInstall(command.ModuleName, command.Cmdline)
		}
		options[idx] = cmdOptions
	}

	return options
}

type ModprobeCommand struct {
	Command    string `yaml:"command,omitempty"`
	ModuleName string `yaml:"modulename,omitempty"`
	Cmdline    string `yaml:"cmdline,omitempty"`
}

func (servers NTPServers) stageOptions() []osbuild.ChronyConfigServer {
	if len(servers) == 0 {
		return nil
	}
	chronyServers := make([]osbuild.ChronyConfigServer, len(servers))
	for idx, server := range servers {
		chronyServers[idx] = osbuild.ChronyConfigServer{
			Hostname: server.Hostname,
			Minpoll:  server.Minpoll,
			Maxpoll:  server.Maxpoll,
			Iburst:   server.Iburst,
			Prefer:   server.Prefer,
		}
	}
	return chronyServers
}

type NetworkConfig struct {
	Enabled    bool `yaml:"enabled,omitempty"`
	NoZeroConf bool `yaml:"no_zero_conf,omitempty"`
}

type CloudInitConfigs []CloudInit

func (cfgs CloudInitConfigs) stageOptions() []*osbuild.CloudInitStageOptions {
	if len(cfgs) == 0 {
		return nil
	}

	options := make([]*osbuild.CloudInitStageOptions, len(cfgs))
	for idx, cfg := range cfgs {
		options[idx] = cfg.stageOptions()
	}

	return options
}

type CloudInit struct {
	Filename string          `yaml:"filename,omitempty"`
	Config   CloudInitConfig `yaml:"config,omitempty"`
}

func (cfg CloudInit) stageOptions() *osbuild.CloudInitStageOptions {
	return &osbuild.CloudInitStageOptions{
		Filename: cfg.Filename,
		Config:   cfg.Config.stageOptions(),
	}
}

type CloudInitConfig struct {
	SystemInfo     *CloudInitConfigSystemInfo `yaml:"system_info,omitempty"`
	DatasourceList []string                   `yaml:"datasource_list,omitempty"`
}

func (cfg CloudInitConfig) stageOptions() osbuild.CloudInitConfigFile {
	return osbuild.CloudInitConfigFile{
		SystemInfo: &osbuild.CloudInitConfigSystemInfo{
			DefaultUser: &osbuild.CloudInitConfigDefaultUser{
				Name: cfg.SystemInfo.DefaultUser.Name,
			},
		},
	}
}

type CloudInitConfigSystemInfo struct {
	Name        string                      `yaml:"name,omitempty"`
	DefaultUser *CloudInitConfigDefaultUser `yaml:"default_user,omitempty"`
}

type CloudInitConfigDefaultUser struct {
	Name string `yaml:"name,omitempty"`
}

type SshdConfig struct {
	PasswordAuthentication *bool `yaml:"password_authentication,omitempty"`
}

func (cfg SshdConfig) stageOptions() *osbuild.SshdConfigStageOptions {
	if cfg.PasswordAuthentication == nil {
		return nil
	}

	return &osbuild.SshdConfigStageOptions{
		Config: osbuild.SshdConfigConfig{
			PasswordAuthentication: cfg.PasswordAuthentication,
		},
	}
}

type RPMConfig struct {
	Macros []RPMMacroFileConfig `yaml:"macros,omitempty"`
}

func (c RPMConfig) stageOptions() *distro.RPMConfig {
	macros := make([]osbuild.RPMMacrosStageOptions, len(c.Macros))
	for idx, macro := range c.Macros {
		macros[idx] = osbuild.RPMMacrosStageOptions{
			Filename: macro.Filename,
			Macros: osbuild.RPMMacros{
				InstallLangs: macro.Macros.InstallLange,
			},
		}
	}
	return &distro.RPMConfig{
		Macros: macros,
	}
}

type RPMMacroFileConfig struct {
	Filename string          `yaml:"filename"`
	Macros   RPMMacrosConfig `yaml:"macros,omitempty"`
}

type RPMMacrosConfig struct {
	InstallLange []string `yaml:"install_langs,omitempty"`
}

type SecurityConfig struct {
	Compliance ComplianceConfig `yaml:"compliance,omitempty"`
	SELinux    SELinuxConfig    `yaml:"selinux,omitempty"`
}

type ComplianceConfig struct {
	DefaultDatastream string `yaml:"default_datastream,omitempty"`
}

type SELinuxConfig struct {
	Disabled bool `yaml:"disabled,omitempty"`
}

type SystemdDropins []SystemdDropin

func (dropins SystemdDropins) stageOptions() []*osbuild.SystemdUnitStageOptions {
	if len(dropins) == 0 {
		return nil
	}

	options := make([]*osbuild.SystemdUnitStageOptions, len(dropins))
	for idx, dropin := range dropins {
		options[idx] = dropin.stageOptions()
	}
	return options
}

type SystemdDropin struct {
	Unit   string              `yaml:"unit,omitempty"`
	Dropin string              `yaml:"dropin,omitempty"`
	Type   string              `yaml:"type,omitempty"`
	Config SystemdDropinConfig `yaml:"config,omitempty"`
}

func (dropin SystemdDropin) stageOptions() *osbuild.SystemdUnitStageOptions {
	return &osbuild.SystemdUnitStageOptions{
		Unit:     dropin.Unit,
		Dropin:   dropin.Dropin,
		UnitType: osbuild.SystemdUnitType(dropin.Type),
		Config:   dropin.Config.stageOptions(),
	}
}

type SystemdDropinConfig struct {
	Service SystemdDropinService `yaml:"service,omitempty"`
	Unit    SystemdDropinUnit    `yaml:"unit,omitempty"`
}

func (cfg SystemdDropinConfig) stageOptions() osbuild.SystemdServiceUnitDropin {
	var vars []osbuild.EnvironmentVariable
	if len(cfg.Service.Environment) > 0 {
		vars = make([]osbuild.EnvironmentVariable, len(cfg.Service.Environment))
		for idx, v := range cfg.Service.Environment {
			vars[idx] = osbuild.EnvironmentVariable(v)
		}
	}

	var service *osbuild.SystemdUnitServiceSection
	if len(vars)+len(cfg.Service.EnvironmentFile) > 0 {
		service = &osbuild.SystemdUnitServiceSection{
			Environment:     vars,
			EnvironmentFile: cfg.Service.EnvironmentFile,
		}
	}

	var unit *osbuild.SystemdUnitSection
	if len(cfg.Unit.ConditionPathExists) > 0 {
		unit = &osbuild.SystemdUnitSection{
			FileExists: cfg.Unit.ConditionPathExists,
		}
	}
	return osbuild.SystemdServiceUnitDropin{
		Service: service,
		Unit:    unit,
	}
}

type SystemdDropinService struct {
	Environment     []KeyValue `yaml:"environment,omitempty"`
	EnvironmentFile []string   `yaml:"environment_file,omitempty"`
}

type SystemdDropinUnit struct {
	ConditionPathExists string `yaml:"condition_path_exists,omitempty"`
}

type SystemdPresets []SystemdPreset

func (presets SystemdPresets) stageOptions() []osbuild.Preset {
	options := make([]osbuild.Preset, len(presets))
	for idx, preset := range presets {
		options[idx] = osbuild.Preset{
			Name:  preset.Name,
			State: osbuild.PresetState(preset.State),
		}
	}

	return options
}

type SystemdPreset struct {
	Name  string `yaml:"name,omitempty"`
	State string `yaml:"state,omitempty"`
}

type ISOConfig struct {
	Label     string                `yaml:"label,omitempty"`
	Preparer  string                `yaml:"preparer,omitempty"`
	Publisher string                `yaml:"publisher,omitempty"`
	Rootfs    ISORootfsConfig       `yaml:"rootfs,omitempty"`
	BootType  *manifest.ISOBootType `yaml:"boot_type,omitempty"`
	Grub2     Grub2Config           `yaml:"grub2,omitempty"`
}

type ISORootfsConfig struct {
	Type     *manifest.ISORootfsType `yaml:"type,omitempty"`
	Excludes []string                `yaml:"excludes,omitempty"`
}

type InstallerConfig struct {
	Anaconda AnacondaConfig `yaml:"anaconda,omitempty"`
	Dracut   DracutConfig   `yaml:"dracut,omitempty"`
	Lorax    LoraxConfig    `yaml:"lorax,omitempty"`

	RPMs RPMsConfig `yaml:"rpms,omitempty"`
}

type AnacondaConfig struct {
	Variant        string   `yaml:"variant,omitempty"`
	EnabledModules []string `yaml:"enabled_modules,omitempty"`
}

type Grub2Config struct {
	DefaultMenuEntry int `yaml:"default_menu_entry,omitempty"`
}

type IgnitionConfig struct {
	Platform string `yaml:"platform,omitempty"`
}

type RootUserConfig struct {
	Lock bool `yaml:"lock,omitempty"`
}

type OSTreeConfig struct {
	Sysroot OSTreeSysrootConfig `yaml:"sysroot,omitempty"`
}

type OSTreeSysrootConfig struct {
	ReadOnly bool `yaml:"readonly,omitempty"`
}

type BootupdConfig struct {
	GenerateMetadata bool `yaml:"generate_metadata,omitempty"`
}

type OSTreeServerConfig struct {
	Port       string `yaml:"port,omitempty"`
	ConfigPath string `yaml:"config_path,omitempty"`
}

type OCIConfig struct {
	Archive OCIArchiveConfig `yaml:"archive,omitempty"`
}

type OCIArchiveConfig struct {
	Command      []string `yaml:"cmd,omitempty"`
	ExposedPorts []string `yaml:"exposed_ports,omitempty"`
}

type KeyValue struct {
	Key   string `yaml:"key"`
	Value string `yaml:"value"`
}

func Load(paths ...string) (BuildConfig, error) {
	// fmt.Println("--------------------------")
	var config BuildConfig
	for _, path := range paths {
		fp, err := os.Open(filepath.Join("data/configs", path))
		if err != nil {
			return BuildConfig{}, err
		}
		decoder := yaml.NewDecoder(fp)
		decoder.KnownFields(true)

		if err := decoder.Decode(&config); err != nil {
			return BuildConfig{}, fmt.Errorf("%s: %w", path, err)
		}
	}

	// fmt.Println(strings.Join(paths, "\n"))
	// fmt.Println("Final package set name list")
	// for name := range config.Content.Packages.Sets {
	// 	fmt.Println(name)
	// }

	return config, nil
}

// ImageTypeFromConfig is a temporary conversion function for verifying image configuration parity.
func ImageTypeFromConfig(config BuildConfig, borrowFrom distro.ImageType) (distro.ImageType, error) {
	var plat platform.Platform
	var distroArch *architecture

	switch bf := borrowFrom.(type) {
	case *imageType:
		plat = bf.platform
		distroArch = bf.arch
	case *bootcImageType:
		// no platform needed
		distroArch = bf.arch
	}

	pt := config.Partitioning.PartitionTable
	packageSets := make(map[string]rpmmd.PackageSet, len(config.Content.RPMs.Sets)+len(config.Installer.RPMs.Sets))

	var osPkgSet, installerPkgSet rpmmd.PackageSet
	for _, set := range config.Content.RPMs.Sets {
		osPkgSet.Include = append(osPkgSet.Include, slices.Clone(set.Include)...)
		osPkgSet.Exclude = append(osPkgSet.Exclude, slices.Clone(set.Exclude)...)
	}
	packageSets["os"] = osPkgSet

	for _, set := range config.Installer.RPMs.Sets {
		installerPkgSet.Include = append(installerPkgSet.Include, slices.Clone(set.Include)...)
		installerPkgSet.Exclude = append(installerPkgSet.Exclude, slices.Clone(set.Exclude)...)
	}
	packageSets["installer"] = installerPkgSet

	var imageFunction imageFunc
	switch config.FunctionName {
	case "disk":
		imageFunction = diskImage
	case "container":
		imageFunction = containerImage
	case "image-installer":
		imageFunction = imageInstallerImage
	case "live-installer":
		imageFunction = liveInstallerImage
	case "ostree-disk":
		imageFunction = ostreeDiskImage
	case "network-installer":
		imageFunction = networkInstallerImage
	case "ostree-commit":
		imageFunction = ostreeCommitImage
	case "tar":
		imageFunction = tarImage
	case "pxe-tar":
		imageFunction = pxeTarImage
	case "ostree-installer":
		imageFunction = ostreeInstallerImage
	case "ostree-simplified-installer":
		imageFunction = ostreeSimplifiedInstallerImage
	case "ostree-container":
		imageFunction = ostreeContainerImage

	// the bootc stuff
	case "bootc_legacy_iso":
		fallthrough
	case "bootc_iso":
		fallthrough
	case "bootc_generic_iso":
		fallthrough
	case "bootc_ostree_iso":
		fallthrough
	case "bootc_disk":
		fallthrough
	case "pxe_tar":
		fallthrough
	default:
		return nil, fmt.Errorf("unhandled image function name: %s", config.FunctionName)
	}

	// NOTE .stageOptions() methods are temporary, for serving this conversion only
	it := imageType{
		name:                   config.Names[0],
		nameAliases:            config.Names[1:],
		arch:                   distroArch,
		filename:               config.Filename,
		mimeType:               config.MIMEType,
		bootable:               config.Bootable,
		defaultSize:            config.DefaultSize,
		exports:                config.Exports,
		compression:            config.Compression,
		requiredPartitionSizes: config.Partitioning.RequiredPartitionSizes,
		partitionTable:         &pt,
		isoLabel:               config.ISO.Label,
		variant:                config.Installer.Anaconda.Variant,
		imageConfig: distro.ImageConfig{
			KernelOptions:          config.System.KernelOptions,
			Locale:                 &config.System.Locale,
			Hostname:               &config.System.Hostname,
			UpdateDefaultKernel:    &config.System.UpdateDefaultKernel,
			DefaultKernel:          &config.System.DefaultKernel,
			EnabledServices:        config.System.Systemd.Services.Enable,
			DisabledServices:       config.System.Systemd.Services.Disable,
			MaskedServices:         config.System.Systemd.Services.Mask,
			DefaultTarget:          &config.System.Systemd.DefaultTarget,
			MachineIdUninitialized: common.ToPtr(config.System.Systemd.MachineID.FirstBoot == "yes"),
			InstallWeakDeps:        &config.Content.RPMs.Options.InstallWeakDeps,
			ExcludeDocs:            &config.Content.RPMs.Options.ExcludeDocs,
			InstallLangs:           config.Content.RPMs.Options.InstallLangs,
			DracutConf:             config.System.Init.Dracut.stageOptions(),
			Keyboard:               config.System.Keyboard.stageOptions(),
			Timezone:               &config.System.Time.Timezone,
			TimeSynchronization:    config.System.Time.chronyStageOptions(),
			Modprobe:               config.System.Modprobe.stageOptions(),
			Sysconfig: &distro.Sysconfig{
				Networking: config.System.Network.Enabled,
				NoZeroConf: config.System.Network.NoZeroConf,
			},
			SystemdLogind:             config.System.Systemd.Logind.Configs.stageOptions(),
			CloudInit:                 config.System.CloudInit.stageOptions(),
			SshdConfig:                config.System.Sshd.stageOptions(),
			SystemdDropin:             config.System.Systemd.Dropins.stageOptions(),
			Presets:                   config.System.Systemd.Presets.stageOptions(),
			NoSELinux:                 &config.System.Security.SELinux.Disabled,
			RPM:                       config.System.RPM.stageOptions(),
			IgnitionPlatform:          &config.System.Ignition.Platform,
			LockRootUser:              &config.System.RootUser.Lock,
			OSTreeConfSysrootReadOnly: &config.System.OSTree.Sysroot.ReadOnly,
			BootupdGenMetadata:        &config.System.Bootupd.GenerateMetadata,
			Files:                     config.Content.Files,
			OSTreeServer: &ostreeserver.OSTreeServer{
				Port:       config.System.OSTreeServer.Port,
				ConfigPath: config.System.OSTreeServer.ConfigPath,
			},
			OCI: &oci.OCI{
				Archive: &oci.OCIArchiveConfig{
					Cmd:          config.System.OCI.Archive.Command,
					ExposedPorts: config.System.OCI.Archive.ExposedPorts,
				},
			},
		},
		installerConfig: distro.InstallerConfig{
			EnabledAnacondaModules:  config.Installer.Anaconda.EnabledModules,
			AdditionalDracutModules: config.Installer.Dracut.AddModules,
			AdditionalDrivers:       config.Installer.Dracut.AddDrivers,
			DefaultMenu:             &config.ISO.Grub2.DefaultMenuEntry,
			LoraxTemplates:          config.Installer.Lorax.Templates,
			LoraxTemplatePackage:    &config.Installer.Lorax.TemplatePackage,
			LoraxLogosPackage:       &config.Installer.Lorax.LogosPackage,
			LoraxReleasePackage:     &config.Installer.Lorax.ReleasePackage,
			InstallWeakDeps:         &config.Installer.RPMs.Options.InstallWeakDeps,
		},
		isoConfig: distro.ISOConfig{
			BootType:       config.ISO.BootType,
			RootfsType:     config.ISO.Rootfs.Type,
			RootfsExcludes: config.ISO.Rootfs.Excludes,
			ErofsOptions: &osbuild.ErofsStageOptions{
				Filename:     "",
				Source:       "",
				ExcludePaths: []string{},
				Compression: &osbuild.ErofsCompression{
					Method: "",
					Level:  nil,
				},
				ExtendedOptions: []string{},
				ClusterSize:     nil,
			},
			Label:        nil,
			Preparer:     &config.ISO.Preparer,
			Publisher:    &config.ISO.Publisher,
			Application:  nil,
			ExcludePaths: []string{},
		},

		ostree: ostreeConfig{
			Name:       config.Content.OSTree.Name,
			RemoteName: config.Content.OSTree.RemoteName,
			Ref:        config.Content.OSTree.Ref,
			URL:        config.Content.OSTree.URL,
		},
		ostreeRef: config.Content.OSTree.Ref, // dupe

		platform: plat,

		blueprint: blueprintOptions{
			// The blueprint contains a few fields that are essentially
			// metadata and not configuration / customizations. These should
			// always be implicitly supported by all image types.
			SupportedOptions: append(slices.Clone(config.Blueprint.SupportedOptions), "name", "version", "description"),
		},
		image: imageFunction,

		packageSets: packageSets,
	}

	return &it, nil
}

func convertSize(s string) datasizes.Size {
	size := new(datasizes.Size)
	if err := size.UnmarshalText([]byte(s)); err != nil {
		panic(err)
	}
	return *size
}

// stupid wrapper to make calls less visible and focus on the mapping
func v[T any](p *T) T {
	return common.ValueOrEmpty(p)
}

func NewConfig(it *imageType) (BuildConfig, error) {

	bc := BuildConfig{
		Names:       append([]string{it.name}, it.nameAliases...),
		Filename:    it.filename,
		MIMEType:    it.mimeType,
		Bootable:    it.bootable,
		DefaultSize: it.defaultSize,
		Exports:     it.exports,
		Blueprint: BlueprintConfig{
			SupportedOptions: it.blueprint.SupportedOptions,
		},
		Content: ContentConfig{
			RPMs: RPMsConfig{
				Sets: it.packageSets,
				Options: RPMsOptionsConfig{
					InstallWeakDeps: v(it.installWeakDeps),
				},
			},
		},
		System: SystemConfig{
			KernelOptions: it.imageConfig.KernelOptions,
			Locale:        v(it.imageConfig.Locale),
			Time: TimeConfig{
				Timezone: v(it.imageConfig.Timezone),
			},
			DefaultKernel:       v(it.imageConfig.DefaultKernel),
			UpdateDefaultKernel: v(it.imageConfig.UpdateDefaultKernel),
			Hostname:            v(it.imageConfig.Hostname),
			Systemd: SystemdConfig{
				DefaultTarget: v(it.imageConfig.DefaultTarget),
				Services: SystemdServices{
					Enable:  it.imageConfig.EnabledServices,
					Disable: it.imageConfig.DisabledServices,
					Mask:    it.imageConfig.MaskedServices,
				},
			},
			Security: SecurityConfig{
				Compliance: ComplianceConfig{
					DefaultDatastream: v(it.imageConfig.DefaultOSCAPDatastream),
				},
				SELinux: SELinuxConfig{
					Disabled: v(it.imageConfig.NoSELinux),
				},
			},
		},
		Partitioning: PartitioningConfig{
			RequiredPartitionSizes: it.requiredPartitionSizes,
			PartitionTable:         v(it.partitionTable),
		},
		DistributionName: it.arch.distro.Name(),
		Depsolver:        "osbuild-depsolve-dnf",
		PackageManager:   "rpm",
		UEFIVendor:       it.platform.GetUEFIVendor(),
		Architecture:     it.arch.Name(),
		Bootloader:       it.platform.GetBootloader().String(),
	}

	return bc, nil
}

// PLATFORM INTERFACE
func (bc BuildConfig) GetArch() arch.Arch {
	a, err := arch.FromString(bc.Architecture)
	common.PanicOnError(err)
	return a
}

func (bc BuildConfig) GetImageFormat() platform.ImageFormat {
	// TODO: add to BuildConfig
	return platform.FORMAT_UNSET
}

func (bc BuildConfig) GetQCOW2Compat() string {
	// TODO: add to BuildConfig
	return ""
}

func (bc BuildConfig) GetBIOSPlatform() string {
	// TODO: add to BuildConfig
	return ""
}

func (bc BuildConfig) GetUEFIVendor() string {
	return bc.UEFIVendor
}

func (bc BuildConfig) GetExtraUEFIArchitectures() []string {
	// TODO: add to BuildConfig
	return nil
}

func (bc BuildConfig) GetZiplSupport() bool {
	return false
}

func (bc BuildConfig) GetPackages() []string {
	return nil
}

func (bc BuildConfig) GetBuildPackages() []string {
	return nil
}

func (bc BuildConfig) GetBootFiles() []platform.BootFile {
	return nil
}
func (bc BuildConfig) GetBootloader() platform.Bootloader {
	bootloader, err := platform.FromString(bc.Bootloader)
	common.PanicOnError(err)
	return bootloader
}

func (bc BuildConfig) GetFIPSMenu() bool {
	// TODO: add to BuildConfig
	return false
}

// ENVIRONMENT INTERFACE
func (bc BuildConfig) GetRepos() []rpmmd.RepoConfig {
	return nil
}

func (bc BuildConfig) GetServices() []string {
	return nil
}
