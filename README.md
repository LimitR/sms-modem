# Read sms from Mikrotik (LTE modem)

### Install
```bash
go install "https://github.com/LimitR/sms-modem"
```

### Getting started
1. Open your terminal in RouterOS
2. Execute these commands:
```at
/ip service enable api
/ip service set api port=8728
/user add name=YOUR_USERNAME password=YOUR_PASSWORD group=full
```
3. Run the tool with your credentials:
```bash
sms-modem 192.168.188.1:8728 YOUR_USERNAME YOUR_PASSWORD 
```
Or (to get only 5 latest SMS messages):
```bash
sms-modem 192.168.188.1:8728 YOUR_USERNAME YOUR_PASSWORD 5
```
If you need only 5 lasted sms