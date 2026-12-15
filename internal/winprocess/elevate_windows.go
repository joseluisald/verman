package winprocess

import (
	"fmt"
	"unsafe"

	"golang.org/x/sys/windows"
)

// Layout de SHELLEXECUTEINFOW definido no SDK do Windows.
type shellExecuteInfo struct {
	size, mask                        uint32
	window                            windows.Handle
	verb, file, parameters, directory *uint16
	show                              int32
	instance                          windows.Handle
	idList                            uintptr
	class                             *uint16
	classKey                          windows.Handle
	hotKey                            uint32
	icon, process                     windows.Handle
}

var shellExecuteEx = windows.NewLazySystemDLL("shell32.dll").NewProc("ShellExecuteExW")

func Elevated(executable, parameters, directory string) (uint32, error) {
	const (
		noCloseProcess = 0x40
		noAsync        = 0x100
		noErrorUI      = 0x400
	)
	verb, _ := windows.UTF16PtrFromString("runas")
	file, err := windows.UTF16PtrFromString(executable)
	if err != nil {
		return 0, err
	}
	args, err := windows.UTF16PtrFromString(parameters)
	if err != nil {
		return 0, err
	}
	dir, err := windows.UTF16PtrFromString(directory)
	if err != nil {
		return 0, err
	}
	info := shellExecuteInfo{mask: noCloseProcess | noAsync | noErrorUI, verb: verb,
		file: file, parameters: args, directory: dir, show: windows.SW_SHOWNORMAL}
	info.size = uint32(unsafe.Sizeof(info))
	if ok, _, err := shellExecuteEx.Call(uintptr(unsafe.Pointer(&info))); ok == 0 {
		return 0, err
	}
	if info.process == 0 {
		return 0, fmt.Errorf("o Windows não retornou o processo do instalador")
	}
	defer windows.CloseHandle(info.process)
	if _, err := windows.WaitForSingleObject(info.process, windows.INFINITE); err != nil {
		return 0, err
	}
	var code uint32
	err = windows.GetExitCodeProcess(info.process, &code)
	return code, err
}
