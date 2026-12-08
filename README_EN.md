# ddns-go-dnshe

[![Go version](https://img.shields.io/github/go-mod/go-version/Apilexagion/ddns-go-dnshe)](https://github.com/Apilexagion/ddns-go-dnshe/blob/master/go.mod)

[中文](https://github.com/Apilexagion/ddns-go-dnshe/blob/master/README.md) | English

Based on [jeessy2/ddns-go](https://github.com/jeessy2/ddns-go), with DNSHE support for multiple domains using separate A / AAAA record and token tables. The upstream MIT license is preserved.

Automatically obtain your public IPv4 or IPv6 address and resolve it to the corresponding domain name service.

- [ddns-go-dnshe](#ddns-go-dnshe)
    - [Features](#features)
    - [Use in system](#use-in-system)
    - [Use in docker](#use-in-docker)
    - [Webhook](#webhook)
    - [Callback](#callback)
    - [DNSHE](#dnshe)
    - [Web interfaces](#web-interfaces)

## Features

- Support Mac, Windows, Linux system, support ARM, x86, RISC-V architecture
- Support domain service providers `Aliyun` `Aliyun ESA` `Tencent` `Dnspod` `Cloudflare` `Huawei` `Callback` `DNSHE` `Baidu` `Porkbun` `GoDaddy` `Namecheap` `NameSilo` `Dynadot` `DNSLA` `Nowcn` `Eranet` `Gcore` `EdgeOne` `IBM NS1 Connect` `Rainyun` `deSEC`
- Support interface / netcard / command to get IP
- Support running as a service
- Default interval is 5 minutes
- Support configuring multiple DNS service providers at the same time
- Support multiple domain name resolution at the same time
- Support multi-level domain name
- Configured on the web page, simple and convenient
- In the web page, you can quickly view the latest 50 logs
- Support Webhook notification
- Support TTL
- Support for some domain service providers to pass [custom parameters](https://github.com/jeessy2/ddns-go/wiki/传递自定义参数) to achieve multi-IP and other functions

> [!NOTE]
> If you enable public network access, it is recommended to use Nginx and other reverse proxy software to enable HTTPS access to ensure security.

## Use in system

- Download and unzip ddns-go from [Releases](https://github.com/Apilexagion/ddns-go-dnshe/releases)
- Run in service mode
  - Mac/Linux: `sudo ./ddns-go -s install`
  - Win(Run as administrator): `.\ddns-go.exe -s install`
- Config
  - Please open the browser and visit `http://localhost:9876` for initial configuration
- [Optional] Uninstall service
  - Mac/Linux: `sudo ./ddns-go -s uninstall`
  - Win(Run as administrator): `.\ddns-go.exe -s uninstall`
- [Optional] Support installation with parameters
  - `-l` listen address
  - `-f` sync frequency(seconds)
  - `-cacheTimes` interval N times compared with service providers
  - `-c` custom configuration file path
  - `-noweb` does not start web service
  - `-skipVerify` skip certificate verification
  - `-dns` custom DNS server
  - `-resetPassword` reset password
- [Optional] Examples
  - 10 minutes to synchronize once, and the configuration file address is specified
    ```bash
    ./ddns-go -s install -f 600 -c /Users/name/.ddns_go_config.yaml
    ```
  - Every 10 seconds to check the local IP changes, every 30 minutes to compare the IP changes, to achieve IP changes immediately trigger updates and will not be limited by the service providers, if the use of api to obtain IP, need to pay attention to the api side of the flow limit
    ```bash
    ./ddns-go -s install -f 10 -cacheTimes 180
    ```
  - reset password
    ```bash
    ./ddns-go -resetPassword 123456
    ```

## Use in docker

Build and start from source. The image, Compose project, and container are named `ddns-go-dnshe`:

```bash
git clone https://github.com/Apilexagion/ddns-go-dnshe.git
cd ddns-go-dnshe
docker compose up -d --build
```

Open `http://127.0.0.1:9876` to configure the service. The port binds to localhost by default. Configuration persists in the `ddns-go-dnshe-data` named volume.

Run `docker compose up -d --build` again after updating the source. Adjust the Compose port binding to allow access from other devices.

For host networking on Linux:

```bash
docker build -f Dockerfile.dev -t ddns-go-dnshe:dev .
docker run -d --name ddns-go-dnshe --restart=unless-stopped --net=host -v ddns-go-dnshe-data:/root ddns-go-dnshe:dev
```

To reset the password:

```bash
docker exec ddns-go-dnshe /app/ddns-go -resetPassword 123456
docker restart ddns-go-dnshe
```

## Webhook

- Support webhook, when the domain name is updated successfully or not, the URL filled in will be called back
- Support variables

  | Variable name  | Comments                                            |
  | -------------- | --------------------------------------------------- |
  | #{ipv4Addr}    | The new IPv4                                        |
  | #{ipv4Result}  | IPv4 update result: `no changed` `success` `failed` |
  | #{ipv4Domains} | IPv4 domains，Split by `,`                          |
  | #{ipv6Addr}    | The new IPv6                                        |
  | #{ipv6Result}  | IPv6 update result: `no changed` `success` `failed` |
  | #{ipv6Domains} | IPv6 domains，Split by `,`                          |
  | #{timestamp}   | Current UTC+0 timestamp in seconds                  |

- If RequestBody is empty, it is a `GET` request, otherwise it is a `POST` request

- <details><summary>Telegram</summary>

  [ddns-telegram-bot](https://github.com/WingLim/ddns-telegram-bot)
  </details>
- <details><summary>Discord</summary>

  - Discord client -> Server -> Channel Settings -> Integration -> View Webhook -> New Webhook -> Copy Webhook URL
  - Input the `Webhook URL` copied from Discord in the URL
  - Input in RequestBody
    ```json
    {
        "content": "The domain name #{ipv4Domains} dynamically resolves to #{ipv4Result}.",
        "embeds": [
            {
                "description": "Domains: #{ipv4Domains}, Result: #{ipv4Result}, IP: #{ipv4Addr}",
                "color": 15258703,
                "author": {
                    "name": "DDNS"
                },
                "footer": {
                    "text": "DDNS #{ipv4Result}"
                }
            }
        ]
    }
    ```
    </details>

- [More webhook configuration reference](https://github.com/jeessy2/ddns-go/issues/327)

## Callback

- Support more third-party DNS service providers through custom callback
- Callback will be called as many times as there are lines in the configured domain name
- Support variables

  | Variable name | Comments                  |
  | ------------- | ------------------------- |
  | #{ip}         | The new IPv4/IPv6 address |
  | #{domain}     | Current domain            |
  | #{recordType} | Record type `A` or `AAAA` |
  | #{ttl}        | TTL                       |
- If RequestBody is empty, it is a `GET` request, otherwise it is a `POST` request

## DNSHE

- DNSHE uses a DDNS Token bound to one A/AAAA record. Create a separate token for each target record under DNSHE's Domain Management -> DDNS.
- Select DNSHE in the configuration page and add one row per record in the IPv4 · A or IPv6 · AAAA table. A single ddns-go configuration can manage multiple records; A rows use the current IPv4 address and AAAA rows use the current IPv6 address.
- The API uses `https://api005.dnshe.com/index.php?m=domain_hub&endpoint=ddns&action=update` with `Authorization: Bearer <DDNS_TOKEN>` and a JSON `ip` request body. `good` means updated and `nochg` means unchanged.
- See the [DNSHE DDNS usage guide](https://my.dnshe.com/knowledgebase/18/DDNS-Usage-Tutorial.html).

## Web interfaces

![screenshots](https://raw.githubusercontent.com/jeessy2/ddns-go/master/ddns-web.png)
