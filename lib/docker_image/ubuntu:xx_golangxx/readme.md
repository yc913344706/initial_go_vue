低版本docker制作基于ubuntu22镜像报错

# 说明

这是一个用于构建包含Golang环境的Ubuntu 22.04基础镜像的工具。

修改 `build.sh` 中的参数，直接 `./build.sh` 即可

# 参数配置

在 `build.sh` 中修改以下参数：
- `UBUNTU_VERSION`：Ubuntu版本，默认为22.04
- `TARGET_GOLANG_VERSION`：Golang版本，默认为1.23.0

# doc
https://www.cnblogs.com/chentiao/p/17407527.html