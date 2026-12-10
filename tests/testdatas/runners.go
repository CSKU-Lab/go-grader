package testdatas

import "github.com/CSKU-Lab/go-grader/domain/models"

var Runners = []models.RunnerConfig{
	{
		ID:          "c_98",
		BuildScript: "#!/bin/bash\n\ngcc main.c -o main",
		RunScript:   "#!/bin/bash\n\n./main",
	},
	{
		ID:          "cpp_test",
		BuildScript: "#!/bin/bash\n\n g++ main.cpp -o main",
		RunScript:   "#!/bin/bash\n\n./main",
	},
	{
		ID:        "python_test",
		RunScript: "#!/bin/bash\n\npython3 main.py",
	},
	{
		ID:          "go_test",
		BuildScript: "#!/bin/bash\n\nexport GOCACHE=\"$(pwd)/.gocache\"\ngo build -o main main.go",
		RunScript:   "#!/bin/bash\n\n./main",
	},
	{
		// Default JVM flags on purpose: without cgroups the JVM cannot start
		// under a 512 MiB --mem (it reserves heap from host RAM).
		ID:          "java_test",
		BuildScript: "#!/bin/bash\n\njavac Main.java",
		RunScript:   "#!/bin/bash\n\njava Main",
	},
}
