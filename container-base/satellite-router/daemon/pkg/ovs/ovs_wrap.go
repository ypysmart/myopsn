package ovs

import (
	"os/exec"
	"github.com/sirupsen/logrus"
)

const BridgeName = "br-sat"

// InitOVSBridge 初始化网桥并连接到 ONOS 控制器
func InitOVSBridge(onosIP string) error {
	// 修复1：强制使用 userspace 数据面 (netdev)
	// 这使得容器内的 OVS 运行在用户态内存中，完全不调用宿主机的 openvswitch 内核模块，避免内核死锁
	cmd := exec.Command("ovs-vsctl", "--may-exist", "add-br", BridgeName, "--", "set", "bridge", BridgeName, "datapath_type=netdev")
	if err := cmd.Run(); err != nil {
		logrus.Errorf("Create OVS Bridge %s Error: %s", BridgeName, err.Error())
		return err
	}

	// 修复2：设置故障安全模式 (fail-secure)
	// 在 ONOS 下发流表之前，禁止任何数据包转发！彻底阻断广播风暴
	cmd = exec.Command("ovs-vsctl", "set-fail-mode", BridgeName, "secure")
	if err := cmd.Run(); err != nil {
		logrus.Errorf("Set fail-mode secure Error: %s", err.Error())
	}

	// 修复3：连接 ONOS 控制器，并强制使用 OpenFlow 1.3 协议
	controllerAddr := "tcp:" + onosIP + ":6653"
	cmd = exec.Command("ovs-vsctl", "set-controller", BridgeName, controllerAddr)
	if err := cmd.Run(); err != nil {
		logrus.Errorf("Set OVS Controller %s Error: %s", controllerAddr, err.Error())
		return err
	}
	
	exec.Command("ovs-vsctl", "set", "bridge", BridgeName, "protocols=OpenFlow13").Run()

	return nil
}

// AddPortToBridge 将新加入容器的网卡挂载到 OVS 网桥上
func AddPortToBridge(ifName string) error {
	cmd := exec.Command("ovs-vsctl", "--may-exist", "add-br", BridgeName)
	err := cmd.Run()
	if err != nil {
		logrus.Errorf("Add port %s to bridge %s Error: %s", ifName, BridgeName, err.Error())
		return err
	}
	return nil
}
