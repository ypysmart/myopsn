package main

import (
	"os"
	"os/signal"
	"satellite/config"
	"satellite/data"
	"satellite/pkg/configure"
	// "satellite/pkg/frr"  // 删掉原来的 frr 包
	"satellite/pkg/ifconfig"
	"satellite/pkg/ovs"    // 引入我们在上一轮写好的 ovs 包
	"syscall"

	"github.com/sirupsen/logrus"
)

func main() {
	// 初始化全局的拓扑数据结构
	data.InitTopoInfoData()

	// 1. 启动容器内的 OVS 守护进程，替代原先的 StartFrr()
	err := ovs.StartOVS()
	if err != nil {
		logrus.Fatalf("Failed to start OVS: %s", err.Error())
		panic(err)
	}

	// 2. 获取 ONOS 控制器的 IP 地址，并初始化 OVS 网桥 (br-sat)
	// 在实际运行时，可以在 emu_config.json 的 "container_envs" 里配置 "ONOS_IP": "你的ONOS地址"
	onosIP := "192.168.41.129"
	if onosIP == "" {
		logrus.Warn("ONOS_IP environment variable is not set. Using default 192.168.1.100")
		onosIP = "192.168.1.100" // 测试阶段，请将此处修改为您实际的 ONOS IP 
	}
	
	err = ovs.InitOVSBridge(onosIP)
	if err != nil {
		logrus.Fatalf("Failed to init OVS Bridge: %s", err.Error())
		panic(err)
	}

	// 3. 启动网卡监听器，一旦 NodeDaemon 塞入新网卡，自动将其挂载到 br-sat 网桥上
	ifconfig.InitInterfaceWatcher()

	// 4. 监听拓扑配置的变化（保留原有逻辑，尽管 SDN 架构下我们主要靠控制器下发流表）
	configure.InitConfigurationWatcher(config.TopoInfoPath)

	// 阻塞主进程，等待退出信号
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	<-sigChan
}
