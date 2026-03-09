package main

import (
    "os/exec"
    "log"
)

// 创建 OVS 网桥并设置控制器
func SetupOVSBridge(bridgeName string, controllerIP string) error {
    // 1. 创建网桥
    exec.Command("ovs-vsctl", "--may-exist", "add-br", bridgeName).Run()
    // 2. 设置 OpenFlow 版本
    exec.Command("ovs-vsctl", "set", "bridge", bridgeName, "protocols=OpenFlow13").Run()
    // 3. 连接到 ONOS 控制器
    target := "tcp:" + controllerIP + ":6653"
    err := exec.Command("ovs-vsctl", "set-controller", bridgeName, target).Run()
    if err != nil {
        log.Printf("Failed to set controller: %v", err)
    }
    return err
}

// 将网卡添加到 OVS 网桥
func AddPortToOVS(bridgeName string, interfaceName string) error {
    err := exec.Command("ovs-vsctl", "--may-exist", "add-port", bridgeName, interfaceName).Run()
    if err != nil {
        log.Printf("Failed to add port %s to %s: %v", interfaceName, bridgeName, err)
    }
    // 必须确保物理网卡处于 UP 状态
    exec.Command("ip", "link", "set", interfaceName, "up").Run()
    return err
}
