package pkg

import "github.com/PaperCodeDevs/Unpkg/pkg/fgui"

type (
	FGUIItemInfo   = fgui.FGUIItemInfo
	FGUISpriteInfo = fgui.FGUISpriteInfo
	FGUIPackInfo   = fgui.FGUIPackInfo
	FGUIImages     = fgui.FGUIImages
)

var OfficialFGUINeed = fgui.OfficialFGUINeed

var (
	ParseFGUIPack         = fgui.ParseFGUIPack
	ListFGUI              = fgui.ListFGUI
	FindFGUIPack          = fgui.FindFGUIPack
	HasFGUIComponent      = fgui.HasFGUIComponent
	CheckOfficialFGUI     = fgui.CheckOfficialFGUI
	CheckShippedFGUI      = fgui.CheckShippedFGUI
	WriteOfficialFGUIDump = fgui.WriteOfficialFGUIDump
	ExtractFGUI           = fgui.ExtractFGUI
	ExtractUIFile         = fgui.ExtractUIFile
	ExtractOfficialFGUI   = fgui.ExtractOfficialFGUI
	OpenReaders           = fgui.OpenReaders
	NewFGUIImages         = fgui.NewFGUIImages
)
