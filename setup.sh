#!/bin/bash

# 编译项目
go build -o tong-mcp ./cmd/mcp/.

# 移动编译后的二进制文件到 bin 目录
mv tong-mcp /Users/juzhongsun/.local/bin/tong-mcp
echo "安装完成！"%    %    