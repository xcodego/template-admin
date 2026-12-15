#!/bin/bash
# shellcheck disable=SC2035
#!/bin/bash
# shellcheck disable=SC2035
if [ $# -ne 1 ]; then
    echo "请输入提交日志"
    exit 1
fi
git add -A
git commit -m "$1"
git pull
git push

