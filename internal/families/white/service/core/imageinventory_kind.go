package core

func ImageDataKind(name string) (kind string, container bool) {
	switch FilepathExt(name) {
	case ".dds", ".png":
		return "file", false
	case ".trb":
		return "trb", true
	case ".xgr", ".xfv", ".bin", ".wpd", ".wdb", ".xwb", ".xwp", ".grs":
		return "wpd", true
	}
	return "", false
}
