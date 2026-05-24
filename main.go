package main

import (
	"fmt"
	"os"
	"os/exec"
	"syscall"
	"ioutil"
)

func main() {
	switch os.Args[1] {
	case "parent":
		parent()
	case "child":
		child()
	default:
		panic("wat should I do")
	}
}

func parent() {
	fmt.Printf("Running %s as %d\n", os.Args[2:], os.Getpid())
	
	cmd := exec.Command("/proc/self/exe", append([]string{"child"}, os.Args[2:]...)...)
	cmd.SysProcAttr = &syscall.SysProcAttr{
		Cloneflags: syscall.CLONE_NEWUTS | syscall.CLONE_NEWPID | syscall.CLONE_NEWNS, //creates new namespaces in PID, UTS, MNT
		Unshareflags: syscall.CLONE_NEWNS, //separates host filesystem from new filesystem
		// mounts
	}
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		fmt.Println("pERROR", err)
		os.Exit(1)
	}
}

func child() {
	fmt.Printf("Running %s as %d\n", os.Args[2:], os.Getpid())
	cg()
	
	must(syscall.Mount("rootfs", "rootfs", "", syscall.MS_BIND, ""))
	must(os.MkdirAll("rootfs/oldrootfs", 0700))
	must(syscall.PivotRoot("rootfs", "rootfs/oldrootfs"))
	must(os.Chdir("/"))
	
	syscall.Sethostname([]byte("container")) //hostnames i.e UTS 

	cmd := exec.Command(os.Args[2], os.Args[3:]...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		fmt.Println("ERROR", err)
		os.Exit(1)
	}
}

func cg(){
	cgroups += "/sys/fs/cgroup/"
	pids += filepath.Join(cgroups, "pids")
	err := os.Mkdir(filepath.Join(pids, "liz"), 0755)
	if err != nil && !os.IsExist(err){
		panic(err)
	}
	must(ioutil.WriteFile(filepath.Join(pids, "liz/pids.max"), []byte("20"), 0700))
}

func must(err error) {
	if err != nil {
		panic(err)
	}
}
