## 参考
[自己动手写Docker.pdf](%E8%87%AA%E5%B7%B1%E5%8A%A8%E6%89%8B%E5%86%99Docker.pdf)<br>
https://github.com/HobbyBear/tinydocker<br>
https://github.com/lixd/mydocker （推荐）
## 实现指令
> 依赖 [busybox.tar](busybox.tar) 作为基础环境，只支持在 Linux 上运行

![img_10.png](img_10.png)
```shell
./my_docker run 
-it   # 是否开启 tty 模式
-mem 100m -cpu 100 -cpuset 2   # 进行资源限制
-v /ect/conf:/etc/conf   # 挂载 volume
-name test   # 指定容器名称
-e name=mydocker   # 设置环境变量
-net   # 开启默认网络配置
sh   # 要执行的指令
```
![img_11.png](img_11.png)
```shell
./my_docker ps   # 查看当前的容器状态
```
![img_12.png](img_12.png)
```shell
./my_docker logs 7133581333   # 查看容器日志
```
![img_13.png](img_13.png)
```shell
./my_docker rm -f  1343690468   # 删除容器
```
![img_14.png](img_14.png)
```shell
./my_docker bridge create   # 初始化默认网桥
./my_docker bridge delete   # 移除默认网桥
```
## Note
### 无法访问 /proc/self/exe
重新挂载 proc
```shell
mount -t proc proc /proc
```
### NameSpace
![img.png](img.png)
### 查看 UTS NameSpace
```shell
readlink /proc/${pid}/ns/uts
```
### 内存控制
```shell
ls /sys/fs/cgroup/memory/
```
![img_1.png](img_1.png)
这些参数控制在当前文件夹下进程的限制，可以创建新的文件夹会拷贝创建相关配置，若是移除对应文件夹使用 rmdir 且需要把其中的 tasks 移动到其他控制组<br>
Docker 就是在对应目录下创建目录修改配置文件来限制容器资源使用的
### /proc 目录下存储各种运行时信息（基于内存）
![img_2.png](img_2.png)
### 启动过程
![img_3.png](img_3.png)
### 获取挂载信息
必须在容器内部获取
```shell
cat /proc/self/mountinfo
```
### 资源限制
![img_4.png](img_4.png)
### 查看可用的文件描述符
```shell
ls -l /proc/self/fd
```
### 父子进程通过 pipe 传递参数
![img_5.png](img_5.png)
### 分层文件系统支持
![img_6.png](img_6.png)
### volume 支持
![img_7.png](img_7.png)
### 停止容器
![img_8.png](img_8.png)
### 网络配置
![img_9.png](img_9.png)
先为每个 docker 创建网络命名空间（在宿主机创建）
```shell
ip netns add ns1
ip netns add ns2
ip netns show   # 查看已有的网络命名空间
```
创建两对互相连接的虚拟网络接口
```shell
ip link add veth0 type veth peer name veth1
ip link add veth2 type veth peer name veth3
ip link show     # 查看现有的连接情况
```
把虚拟网络接口的一端放入对应命名空间
```shell
ip link set veth0 netns ns1 # 设置网络接口到对应的命名空间
ip link set veth2 netns ns2
ip link show    # 查看默认命名空间下的连接情况
```
创建网桥
```shell
yum install bridge-utils # 安装网桥管理工具
brctl addbr br0   # 添加网桥
```
把位于默认命名空间的虚拟网络接口接入网桥
```shell
brctl addif br0 veth1
brctl addif br0 veth3
brctl show   # 查看网桥与网桥连接状况
```
为网桥分配 ip 并启动
```shell
ip addr add 172.18.0.1/24 dev br0
ip link set br0 up
```
为容器内的网络接口分配 ip 并启动
```shell
ip netns exec ns1 ip addr add 172.18.0.2/24 dev veth0
ip netns exec ns1 ip link set veth0 up

ip netns exec ns2 ip addr add 172.18.0.3/24 dev veth2
ip netns exec ns2 ip link set veth2 up
```
启用连接在网桥的网络接口
```shell
ip link set veth1 up
ip link set veth3 up
```
恢复环境
```shell
ip link set br0 down  # 先停止网桥
brctl delbr br0    # 删除网桥
ip netns del ns1  # 删除网络命名空间，会同步清除无效连接接口
```