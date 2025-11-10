package main

import (
	"context"
	"log"
	"os/exec"
	"runtime"

	wailsrt "github.com/wailsapp/wails/v2/pkg/runtime"
)

// App struct
type App struct {
	ctx        context.Context
	subprocess []*exec.Cmd
}

// NewApp creates a new App application struct
func NewApp() *App {
	return &App{}
}

// startup is called when the app starts. The context is saved
// so we can call the runtime methods
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	a.subprocess = []*exec.Cmd{}
}

// 检查ssh命令是否存在
func (a *App) CheckSSH() bool {
	exe := "ssh"
	if runtime.GOOS == "windows" {
		exe = "C:\\Windows\\System32\\OpenSSH\\ssh.exe"
	}
	_, err := exec.LookPath(exe)
	return err == nil
}

// 检查chrome是否在各个操作系统默认目录 返回chrome路径
func (a *App) CheckChrome() string {
	// 获取chrome路径
	chromePath := ""
	switch runtime.GOOS {
	case "windows":
		chromePath = "C:\\Program Files\\Google\\Chrome\\Application\\chrome.exe"
	case "darwin":
		chromePath = "/Applications/Google Chrome.app/Contents/MacOS/Google Chrome"
	case "linux":
		chromePath = "/usr/bin/google-chrome"
	}
	// 判断路径是否存在
	_, err := exec.LookPath(chromePath)
	if err != nil {
		return ""
	}
	return chromePath
}

// OpenFile 打开文件选择对话框
func (a *App) OpenFile() string {
	// 配置选项
	options := wailsrt.OpenDialogOptions{
		DefaultDirectory: "", // 默认目录
		DefaultFilename:  "", // 默认文件名
		Filters:          []wailsrt.FileFilter{},
		Title:            "选择Chrome",
	}

	// 打开文件选择框
	filePath, err := wailsrt.OpenFileDialog(a.ctx, options)
	if err != nil {
		return ""
	}

	return filePath
}

// 打开ssh代理
func (a *App) OpenSSHProxy(username string, lhost string, rip string, rport string) error {
	// 执行下面的命令
	// ssh -D 0.0.0.0:1080 user@
	if rport == "" {
		rport = "22"
	}
	if runtime.GOOS == "windows" {
		cmd := exec.Command("powershell",
			"-NoProfile",
			"-Command",
			`Start-Process powershell -ArgumentList '-NoExit','-Command','ssh -D `+lhost+` `+username+`@`+rip+` -p `+rport+`'`)
		a.subprocess = append(a.subprocess, cmd)
		err := cmd.Start()
		log.Println("ssh pid", cmd.Process.Pid)
		return err
	} else {
		cmd := exec.Command("ssh", "-D", lhost, username+"@"+rip, "-p", rport)
		log.Println("ssh", "-D", lhost, username+"@"+rip, "-p", rport)
		a.subprocess = append(a.subprocess, cmd)
		err := cmd.Start()
		log.Println("ssh pid", cmd.Process.Pid)
		return err
	}

}

// 打开chrome
func (a *App) OpenBrowser(chromepath string, proxyport string, rhost string) error {
	// 执行下面的命令
	// chrome --proxy-server="socks5://127.0.0.1:1080"
	cmd := exec.Command(chromepath, "--proxy-server=socks5://127.0.0.1:"+proxyport)
	log.Println(chromepath, "--proxy-server=socks5://127.0.0.1:"+proxyport)
	a.subprocess = append(a.subprocess, cmd)
	err := cmd.Start()
	log.Println("chrome pid", cmd.Process.Pid)
	return err
}

func (a *App) shutdown(ctx context.Context) {
	// for _, cmd := range a.subprocess {
	// 	if cmd != nil {
	// 		if runtime.GOOS == "windows" {
	// 			killCmd := exec.Command("taskkill", "/F", "/T", "/PID", strconv.Itoa(cmd.Process.Pid))
	// 			log.Println("taskkill", "/F", "/T", "/PID", strconv.Itoa(cmd.Process.Pid))
	// 			killCmd.Run()
	// 		} else {
	// 			cmd.Process.Kill()
	// 		}
	// 	}
	// }
}
