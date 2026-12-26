package steamhook

var KnownBuilds = []KnownBuild{
	{
		ID:      "1794536281",
		Variant: "macos-signed-2",
		Files: []KnownFile{
			{Path: "steamclient.dylib", SHA256: "55a9341f7e411f52bae049193a98071ae666b0fddb90ab3cae6aa527d9d84335", Package: "bins_client_osx.zip.c1d93228878a4ca2488f1da9ca24dde7197c1142"},
			{Path: "steam_osx", SHA256: "99cc08899ce366b9518c0a3782d1ae5954762894d2bf54cc2069c41df86162af", Package: "steam_osx_macos-signed-2.zip.76001f26b3188f51f20785f4922d2f12e2e6caec"},
		},
		Client: ClientCode{
			UUID:    "221faa3a6a2c36c99130b0a45028af1b",
			Enabled: Instruction{Address: 0x6bab8c, Original: 0x1a9f17e8, Patched: 0x52800028},
			Stop:    Instruction{Address: 0x119c84c, Original: 0x3707fd00, Patched: 0x17ffffe8},
		},
	},
	{
		ID:      "1794536281",
		Variant: "plain",
		Files: []KnownFile{
			{Path: "steamclient.dylib", SHA256: "55a9341f7e411f52bae049193a98071ae666b0fddb90ab3cae6aa527d9d84335", Package: "bins_client_osx.zip.c1d93228878a4ca2488f1da9ca24dde7197c1142"},
			{Path: "steam_osx", SHA256: "c15565c65c77a65322511e083caa1475d23dfbaa883a631494c4ef085ce6fdd1", Package: "steam_osx.zip.123e64db983cc79c9c7ccba3157882494939b1d9"},
		},
		Client: ClientCode{
			UUID:    "221faa3a6a2c36c99130b0a45028af1b",
			Enabled: Instruction{Address: 0x6bab8c, Original: 0x1a9f17e8, Patched: 0x52800028},
			Stop:    Instruction{Address: 0x119c84c, Original: 0x3707fd00, Patched: 0x17ffffe8},
		},
	},
	{
		ID:      "1797911173",
		Variant: "macos-signed-2",
		Files: []KnownFile{
			{Path: "steamclient.dylib", SHA256: "f2901c716d62d2bc4b137ba68ae28536791daa3fa8e5e52521cae8b266d19521", Package: "bins_client_osx.zip.1760323a588789b02daa57074fb2c64c367d30ab"},
			{Path: "steam_osx", SHA256: "4146ff7fa4b0189d7800316637adf23623e918de950639a0e5a381474156a3da", Package: "steam_osx_macos-signed-2.zip.2f67dec8e70a3adb79326215bb83a50b664d9d4f"},
		},
		Client: ClientCode{
			UUID:    "8aa3d93ef2cd36d8ab5beb5cf81ee31a",
			Enabled: Instruction{Address: 0x6cc020, Original: 0x1a9f17e8, Patched: 0x52800028},
			Stop:    Instruction{Address: 0x12be58c, Original: 0x3707fd00, Patched: 0x17ffffe8},
		},
	},
	{
		ID:      "1797911173",
		Variant: "plain",
		Files: []KnownFile{
			{Path: "steamclient.dylib", SHA256: "f2901c716d62d2bc4b137ba68ae28536791daa3fa8e5e52521cae8b266d19521", Package: "bins_client_osx.zip.1760323a588789b02daa57074fb2c64c367d30ab"},
			{Path: "steam_osx", SHA256: "b00b19d780cf69692f30d66b7c7de1669f3d12bac4a0cf7902e545ffaf811dde", Package: "steam_osx.zip.cd1e29b8325c8ef8a50e5207e43dbcc9f5737ba8"},
		},
		Client: ClientCode{
			UUID:    "8aa3d93ef2cd36d8ab5beb5cf81ee31a",
			Enabled: Instruction{Address: 0x6cc020, Original: 0x1a9f17e8, Patched: 0x52800028},
			Stop:    Instruction{Address: 0x12be58c, Original: 0x3707fd00, Patched: 0x17ffffe8},
		},
	},
}
