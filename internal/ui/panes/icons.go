package panes

import (
	"image/color"
	"path"
	"strings"

	"charm.land/lipgloss/v2"
)

// Nerd Fonts v3 codepoints. Rendering them requires a patched font in the terminal.

type fileIcon struct {
	glyph string
	color color.Color
}

var showIcons bool

// SetNerdFontIcons enables file and folder icons in file lists.
func SetNerdFontIcons(enabled bool) {
	showIcons = enabled
}

var (
	iconDefault    = fileIcon{"\U000f0214", lipgloss.Color("#878787")} // md-file
	iconDirClosed  = fileIcon{"\U000f024b", lipgloss.Color("#878787")} // md-folder
	iconDirOpen    = fileIcon{"\U000f0770", lipgloss.Color("#878787")} // md-folder_open
	iconConfig     = fileIcon{"\ue615", lipgloss.Color("#6d8086")}     // seti-config
	iconImage      = fileIcon{"\ue60d", lipgloss.Color("#a074c4")}     // seti-image
	iconAudio      = fileIcon{"\uf001", lipgloss.Color("#00afff")}     // fa-music
	iconVideo      = fileIcon{"\uf03d", lipgloss.Color("#fd971f")}     // fa-video_camera
	iconArchive    = fileIcon{"\uf410", lipgloss.Color("#eca517")}     // oct-file_zip
	iconMesh       = fileIcon{"\U000f01a7", lipgloss.Color("#a074c4")} // md-cube_outline
	iconUnreal     = fileIcon{"\ue8cd", lipgloss.Color("#d4d4d4")}     // dev-unrealengine
	iconBinary     = fileIcon{"\ueae8", lipgloss.Color("#9f0500")}     // cod-file_binary
	iconShell      = fileIcon{"\ue795", lipgloss.Color("#89e051")}     // dev-terminal
	iconCpp        = fileIcon{"\ue61d", lipgloss.Color("#519aba")}     // custom-cpp
	iconHeader     = fileIcon{"\uf0fd", lipgloss.Color("#a074c4")}     // fa-square_h
	iconVisualStd  = fileIcon{"\ue70c", lipgloss.Color("#854cc7")}     // dev-visualstudio
	iconText       = fileIcon{"\U000f0219", lipgloss.Color("#89e051")} // md-file_document
	iconMarkdown   = fileIcon{"\uf48a", lipgloss.Color("#dddddd")}     // oct-markdown
	iconGitIgnored = fileIcon{"\ue65d", lipgloss.Color("#41535b")}     // seti-git_ignore
)

var iconsByName = map[string]fileIcon{
	"cmakelists.txt": {"\ue794", lipgloss.Color("#6d8086")}, // dev-cmake
	"makefile":       {"\ue615", lipgloss.Color("#6d8086")},
	"dockerfile":     {"\uf308", lipgloss.Color("#458ee6")}, // linux-docker
	".gitignore":     iconGitIgnored,
	".p4ignore":      iconGitIgnored,
	".gitattributes": iconGitIgnored,
}

var iconsByExt = map[string]fileIcon{
	".c":    {"\ue61e", lipgloss.Color("#599eff")}, // custom-c
	".cc":   iconCpp,
	".cpp":  iconCpp,
	".cxx":  iconCpp,
	".inl":  iconCpp,
	".h":    iconHeader,
	".hh":   iconHeader,
	".hpp":  iconHeader,
	".hxx":  iconHeader,
	".cs":   {"\U000f031b", lipgloss.Color("#596706")}, // md-language_csharp
	".go":   {"\ue627", lipgloss.Color("#519aba")},     // seti-go
	".rs":   {"\ue7a8", lipgloss.Color("#dea584")},     // dev-rust
	".py":   {"\ue606", lipgloss.Color("#ffbc03")},     // seti-python
	".lua":  {"\ue620", lipgloss.Color("#51a0cf")},     // seti-lua
	".js":   {"\ue74e", lipgloss.Color("#cbcb41")},     // dev-javascript
	".ts":   {"\ue628", lipgloss.Color("#519aba")},     // seti-typescript
	".java": {"\ue738", lipgloss.Color("#cc3e44")},     // dev-java
	".html": {"\uf13b", lipgloss.Color("#e44d26")},     // fa-html5
	".css":  {"\ue749", lipgloss.Color("#42a5f5")},     // dev-css3

	".sh":   iconShell,
	".bash": iconShell,
	".fish": iconShell,
	".zsh":  iconShell,
	".ps1":  {"\U000f0a0a", lipgloss.Color("#4273ca")}, // md-powershell
	".bat":  {"\U000f0a0a", lipgloss.Color("#4273ca")},
	".cmd":  {"\U000f0a0a", lipgloss.Color("#4273ca")},

	".json": {"\U000f0626", lipgloss.Color("#cbcb41")}, // md-code_json
	".xml":  {"\U000f05c0", lipgloss.Color("#e37933")}, // md-xml
	".yml":  {"\ue6a8", lipgloss.Color("#6d8086")},     // seti-yml
	".yaml": {"\ue6a8", lipgloss.Color("#6d8086")},
	".toml": iconConfig,
	".ini":  iconConfig,
	".cfg":  iconConfig,
	".conf": iconConfig,
	".md":   iconMarkdown,
	".txt":  iconText,
	".log":  iconText,
	".pdf":  {"\ueaeb", lipgloss.Color("#b30b00")}, // cod-file_pdf

	".sln":     iconVisualStd,
	".vcxproj": iconVisualStd,
	".csproj":  iconVisualStd,
	".props":   iconVisualStd,

	".uasset":   iconUnreal,
	".umap":     iconUnreal,
	".uproject": iconUnreal,
	".uplugin":  iconUnreal,

	".png":  iconImage,
	".jpg":  iconImage,
	".jpeg": iconImage,
	".gif":  iconImage,
	".bmp":  iconImage,
	".tga":  iconImage,
	".dds":  iconImage,
	".exr":  iconImage,
	".hdr":  iconImage,
	".tif":  iconImage,
	".tiff": iconImage,
	".svg":  iconImage,
	".psd":  {"\ue7b8", lipgloss.Color("#519aba")}, // dev-photoshop

	".fbx":   iconMesh,
	".obj":   iconMesh,
	".gltf":  iconMesh,
	".glb":   iconMesh,
	".abc":   iconMesh,
	".blend": {"\U000f00ab", lipgloss.Color("#ea7600")}, // md-blender_software

	".wav":  iconAudio,
	".mp3":  iconAudio,
	".ogg":  iconAudio,
	".flac": iconAudio,
	".mp4":  iconVideo,
	".mov":  iconVideo,
	".avi":  iconVideo,
	".mkv":  iconVideo,
	".webm": iconVideo,

	".zip": iconArchive,
	".7z":  iconArchive,
	".rar": iconArchive,
	".gz":  iconArchive,
	".tar": iconArchive,
	".pak": iconArchive,

	".exe": iconBinary,
	".dll": iconBinary,
	".so":  iconBinary,
	".lib": iconBinary,
	".a":   iconBinary,
	".pdb": iconBinary,
}

func iconForFile(name string) fileIcon {
	lower := strings.ToLower(path.Base(name))
	if icon, ok := iconsByName[lower]; ok {
		return icon
	}
	if icon, ok := iconsByExt[path.Ext(lower)]; ok {
		return icon
	}
	return iconDefault
}

func iconForDir(expanded bool) fileIcon {
	if expanded {
		return iconDirOpen
	}
	return iconDirClosed
}

// iconPrefix returns the icon and trailing space as plain text, or "" when icons are disabled.
func iconPrefix(icon fileIcon) string {
	if !showIcons {
		return ""
	}
	return icon.glyph + " "
}

// styledIconPrefix is iconPrefix with the icon's own color applied on top of base,
// so a row's cursor background carries across the icon.
func styledIconPrefix(icon fileIcon, base lipgloss.Style) string {
	if !showIcons {
		return ""
	}
	return base.Foreground(icon.color).Render(icon.glyph) + base.Render(" ")
}

// onRow returns s with the row style's unset properties (the cursor background) merged in.
func onRow(s lipgloss.Style, row *lipgloss.Style) lipgloss.Style {
	if row == nil {
		return s
	}
	return s.Inherit(*row)
}

// iconPrefixWidth is the number of columns iconPrefix occupies.
func iconPrefixWidth() int {
	if !showIcons {
		return 0
	}
	return 2
}
