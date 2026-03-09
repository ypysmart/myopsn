package ovs

import (
	"os"
	"os/exec"

	"github.com/sirupsen/logrus"
)

// StartOVS 在缺乏 systemd 的 Docker 容器内部手动拉起 OVS 进程
func StartOVS() error {
	// 1. 创建 OVS 运行所需的目录
	os.MkdirAll("/var/run/openvswitch", 0755)
	os.MkdirAll("/etc/openvswitch", 0755)

	// 2. 初始化 OVS 数据库（如果尚未创建）
	if _, err := os.Stat("/etc/openvswitch/conf.db"); os.IsNotExist(err) {
		cmdInitDb := exec.Command("ovsdb-tool", "create", "/etc/openvswitch/conf.db", "/usr/share/openvswitch/vswitch.ovsschema")
		if err := cmdInitDb.Run(); err != nil {
			logrus.Errorf("Init ovsdb failed: %v", err)
			return err
		}
	}

	// 3. 启动 ovsdb-server (后台运行)
	cmdDb := exec.Command("ovsdb-server", "/etc/openvswitch/conf.db",
		"--remote=punix:/var/run/openvswitch/db.sock",
		"--pidfile", "--detach")
	if err := cmdDb.Run(); err != nil {
		logrus.Errorf("Start ovsdb-server failed: %v", err)
		return err
	}

	// 4. 初始化 VSCTL
	exec.Command("ovs-vsctl", "--no-wait", "init").Run()

	// 5. 启动主交换机进程 ovs-vswitchd (后台运行)
	cmdVswitchd := exec.Command("ovs-vswitchd", "--pidfile", "--detach")
	if err := cmdVswitchd.Run(); err != nil {
		logrus.Errorf("Start ovs-vswitchd failed: %v", err)
		return err
	}

	logrus.Info("Open vSwitch components started successfully in container.")
	return nil
}
