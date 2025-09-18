#!/bin/bash
# 优雅终止时间5分钟
num=60
while [ 0 -lt $num ]; do
        jsonResult=$(curl http://localhost:8001/ai/check)
        echo "$(date) ai check rsp is ${jsonResult}"
        running_query_count=$(echo $jsonResult | jq -r '.total')
        if [ $running_query_count -eq 0 ]; then
                echo "$(date) running_query_count==0, exit"
                sleep 2                
                ps -ef | grep "tail -f /dev/null" | grep -v grep | awk '{print $2}' | xargs kill -9
                exit 0
        fi
        sleep 5
        num=$(expr $num - 1)
done