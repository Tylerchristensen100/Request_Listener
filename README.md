# RequestListener

View your requests from a given IP address.

Includes a frontend to view the requests and a server component to receive requests and return information about the request back.



- Frontend: [https://listen.freethegnomes.org/index](https://listen.freethegnomes.org/index)
- Server: https://listen.freethegnomes.org/*



### Frontend
![Request Listener Frontend](.github/frontend.png)


### Backend
Response
```json
{
    "body":"",
    "ipAddress":"REQUEST IP",
    "message":"Request Recieved",
    "origin":"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) ",
    "path":"/path/of/request"
}
```