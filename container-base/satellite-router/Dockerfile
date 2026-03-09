FROM build-base

# 确保安装了 OVS 和 telnet，并清理 apt 缓存以减小镜像体积
RUN apt-get update && apt-get install -y \
    openvswitch-switch \
    telnet \
    && rm -rf /var/lib/apt/lists/*

# 原本复制 FRR 配置的行不再需要，删除 COPY materials/daemons /etc/frr/daemons
COPY scripts/entrypoint /Workspace/entrypoint
RUN chmod +x /Workspace/entrypoint
CMD [ "/Workspace/entrypoint" ]
