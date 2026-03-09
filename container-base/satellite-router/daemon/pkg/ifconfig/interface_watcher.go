package ifconfig

import (
	"satellite/data"
	"satellite/pkg/ovs" // 引用刚刚写的 ovs 包
	"time"

	"github.com/sirupsen/logrus"
	"github.com/vishvananda/netlink"
)

const checkGap = 500 * time.Millisecond

var linkReadymap = make(map[string]bool)

func InitInterfaceWatcher() {
	go InterfaceWatcher()
}

func InterfaceWatcher() {
	for {
		links, err := netlink.LinkList()
		if err != nil {
			logrus.Errorf("Get Link List Error: %s", err.Error())
			time.Sleep(checkGap)
			continue
		}

		for _, link := range links {
			ifName := link.Attrs().Name
			
			// 【核心修改】忽略 lo、OVS自身的内部接口，以及我们的管理网卡 eth0
			// 补充排除 ovs-netdev，防止把它当成拓扑链路挂载
			if ifName == "lo" || ifName == ovs.BridgeName || ifName == "ovs-system" || ifName == "ovs-netdev" || ifName == "eth0" {
				continue
			}

			if linkReadymap[ifName] {
				continue
			} else if topoInfo, ok := data.TopoInfo.LinkInfos[ifName]; ok {
				if topoInfo == nil {
					continue
				}
				
				// 给网卡配置 IP
				err = SetInterfaceIP(ifName, topoInfo.V4Addr)
				if err != nil {
					logrus.Errorf("Set Addr %s to %s Error: %s", topoInfo.V4Addr, ifName, err.Error())
					continue
				}

				// 将其加入 OVS 网桥交由 ONOS 接管
				err = ovs.AddPortToBridge(ifName)
				if err != nil {
					continue
				}

				logrus.Infof("Init Interface %s to OVS Success.", ifName)
				linkReadymap[ifName] = true
			} else {
				linkReadymap[ifName] = false
			}
		}
		time.Sleep(checkGap)
	}
}