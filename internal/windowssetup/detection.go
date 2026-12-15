package windowssetup

import (
	"fmt"
	"strings"
)

type registeredInstaller struct {
	name, publisher, version, view string
}

func detectRegistrations(entries []registeredInstaller, v14 map[string]string, iis bool) map[string]Installation {
	result := make(map[string]Installation)
	if iis {
		result[iisID] = Installation{Installed: true}
	}
	for _, entry := range entries {
		if id := installerID(entry); id != "" {
			result[id] = Installation{Installed: true, Version: entry.version}
		}
	}
	for arch, version := range v14 {
		version = strings.TrimPrefix(version, "v")
		var major, minor int
		if n, _ := fmt.Sscanf(version, "%d.%d", &major, &minor); n != 2 || major != 14 {
			continue
		}
		// O Visual Studio 2026 começa na geração 14.50 do MSVC.
		result["vc-v14-"+arch] = Installation{Installed: minor >= 50, Version: version}
		result["vc-2015-"+arch] = Installation{Installed: true, Version: version, ProvidedByV14: minor > 0}
	}
	return result
}

func installerID(entry registeredInstaller) string {
	name := strings.Join(strings.Fields(strings.ToLower(entry.name)), " ")
	microsoft := strings.EqualFold(entry.publisher, "Microsoft Corporation")
	if strings.EqualFold(entry.publisher, "LeXtudio") && strings.HasPrefix(name, "php manager 2 for iis ") {
		switch entry.view {
		case "x64":
			return phpManagerID
		case "x86":
			return phpManagerX86ID
		}
	}
	if entry.view == "x64" {
		switch {
		case microsoft && name == "iis url rewrite module 2":
			return rewriteID
		case microsoft && name == "microsoft application request routing 3.0":
			return arrID
		case microsoft && strings.HasPrefix(name, "microsoft web deploy 4"):
			return webDeployID
		case microsoft && name == "microsoft odbc driver 18 for sql server":
			return odbcID
		case microsoft && strings.HasPrefix(name, "microsoft .net 10.") && strings.Contains(name, "windows server hosting"):
			return hostingID
		}
	}
	if !microsoft || !strings.Contains(name, " redistributable") {
		return ""
	}
	for _, year := range []string{"2005", "2008", "2010", "2012", "2013", "2015"} {
		if !strings.HasPrefix(name, "microsoft visual c++ "+year+" ") {
			continue
		}
		for _, arch := range []string{"x86", "x64"} {
			if strings.Contains(name, "("+arch+")") || strings.Contains(name+" ", " "+arch+" ") {
				return "vc-" + year + "-" + arch
			}
		}
		// O MSI x86 de 2005 omite a arquitetura do nome.
		if year == "2005" && entry.view == "x86" {
			return "vc-2005-x86"
		}
	}
	return ""
}
