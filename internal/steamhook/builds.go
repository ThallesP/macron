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
		ID:      "1797451042",
		Variant: "macos-signed-2",
		Files: []KnownFile{
			{Path: "steamclient.dylib", SHA256: "43584296436dd0de8ed67029b91b1af738dc1f33b8ff17ca6a79331b15b81305", Package: "bins_client_osx.zip.19c6872b510a2feac245d2d93369b061aa37c8a6"},
			{Path: "steam_osx", SHA256: "3a4b046970d6d3c8a4568e1e4ea341e3c0f8cd586a7ee0b15e48cf753edfdbd5", Package: "steam_osx_macos-signed-2.zip.1cf630709105b8a28dd896ec8d048e8bf7dcd911"},
		},
		Client: ClientCode{
			UUID:    "4313d74a9684361297c22c05a01d8edf",
			Enabled: Instruction{Address: 0x6cbbc4, Original: 0x1a9f17e8, Patched: 0x52800028},
			Stop:    Instruction{Address: 0x12be10c, Original: 0x3707fd00, Patched: 0x17ffffe8},
		},
	},
	{
		ID:      "1797451042",
		Variant: "plain",
		Files: []KnownFile{
			{Path: "steamclient.dylib", SHA256: "43584296436dd0de8ed67029b91b1af738dc1f33b8ff17ca6a79331b15b81305", Package: "bins_client_osx.zip.19c6872b510a2feac245d2d93369b061aa37c8a6"},
			{Path: "steam_osx", SHA256: "4ca16ef90689ee58dd79833c3e823bbf66c7aba4a9c4c6e5c68bd60e17b996f6", Package: "steam_osx.zip.653bf3165aad02925932f1285dca42e8a934cc5f"},
		},
		Client: ClientCode{
			UUID:    "4313d74a9684361297c22c05a01d8edf",
			Enabled: Instruction{Address: 0x6cbbc4, Original: 0x1a9f17e8, Patched: 0x52800028},
			Stop:    Instruction{Address: 0x12be10c, Original: 0x3707fd00, Patched: 0x17ffffe8},
		},
	},
}
