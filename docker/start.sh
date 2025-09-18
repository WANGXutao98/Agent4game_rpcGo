#!/bin/bash
source const.sh
nohup ./${PROC} >> app.log 2>&1 &

chmod a+x check_all.sh

# check crontab
op_path=`pwd`
cd /tmp; crontab -l > cron.tmp
if [ `cat cron.tmp | grep "${op_path}" | grep -v "^#" | wc -l` -lt 1 ]; then
    echo -e "\033[32;1mAdd check_all to crontab..\033[0m"
    echo "*/1 * * * * cd ${op_path}; ./check_all.sh > /dev/null 2>&1" >> cron.tmp
    crontab cron.tmp
fi
rm cron.tmp
cd -
