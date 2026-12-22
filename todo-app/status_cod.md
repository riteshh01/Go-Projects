+======================================================================+
|                    HTTP STATUS CODES - GO                            |
+======================================================================+

1. 2xx - SUCCESS
   Meaning: Request successfully processed.

+----------------------------------+--------+--------------------------+
| Go Constant                      | Code   | Meaning                  |
+----------------------------------+--------+--------------------------+
| http.StatusOK                    | 200    | Request successful       |
| http.StatusCreated               | 201    | Resource created         |
| http.StatusAccepted              | 202    | Request accepted         |
| http.StatusNoContent             | 204    | Success, no response body|
+----------------------------------+--------+--------------------------+


2. 3xx - REDIRECTION
   Meaning: Client needs to redirect to another location.

+----------------------------------+--------+--------------------------+
| Go Constant                      | Code   | Meaning                  |
+----------------------------------+--------+--------------------------+
| http.StatusMovedPermanently      | 301    | Permanently moved        |
| http.StatusFound                 | 302    | Temporary redirect       |
| http.StatusNotModified           | 304    | Cached resource valid    |
| http.StatusTemporaryRedirect     | 307    | Temporary redirect       |
|                                  |        | (preserves HTTP method)  |
| http.StatusPermanentRedirect     | 308    | Permanent redirect       |
|                                  |        | (preserves HTTP method)  |
+----------------------------------+--------+--------------------------+


3. 4xx - CLIENT ERRORS
   Meaning: Something is wrong with the client's request.

+----------------------------------+--------+--------------------------+
| Go Constant                      | Code   | Meaning                  |
+----------------------------------+--------+--------------------------+
| http.StatusBadRequest            | 400    | Invalid request          |
| http.StatusUnauthorized          | 401    | Authentication required |
| http.StatusPaymentRequired       | 402    | Payment required         |
| http.StatusForbidden             | 403    | Access not allowed       |
| http.StatusNotFound              | 404    | Resource not found       |
| http.StatusMethodNotAllowed      | 405    | HTTP method not supported|
| http.StatusNotAcceptable         | 406    | Response format invalid  |
| http.StatusConflict              | 409    | Resource conflict        |
| http.StatusGone                  | 410    | Resource no longer exists|
| http.StatusUnprocessableEntity   | 422    | Validation failed       |
| http.StatusTooManyRequests       | 429    | Too many requests        |
+----------------------------------+--------+--------------------------+

   IMPORTANT: 401 vs 403

   401 UNAUTHORIZED:
   -> User is not properly authenticated.

   403 FORBIDDEN:
   -> User is authenticated but lacks permission.


4. 5xx - SERVER ERRORS
   Meaning: Server failed to process a valid request.

+----------------------------------+--------+--------------------------+
| Go Constant                      | Code   | Meaning                  |
+----------------------------------+--------+--------------------------+
| http.StatusInternalServerError   | 500    | Internal server error    |
| http.StatusNotImplemented        | 501    | Feature not implemented  |
| http.StatusBadGateway            | 502    | Invalid upstream response|
| http.StatusServiceUnavailable    | 503    | Server unavailable       |
| http.StatusGatewayTimeout        | 504    | Upstream server timeout  |
+----------------------------------+--------+--------------------------+


5. TODO API - STATUS CODE MAPPING

+----------------------------------+--------+--------------------------+
| Scenario                         | Code   | Status                   |
+----------------------------------+--------+--------------------------+
| Successfully fetched Todos       | 200    | OK                       |
| Successfully created Todo        | 201    | Created                  |
| Successfully updated Todo        | 200    | OK                       |
| Successfully deleted Todo        | 204    | No Content               |
| Invalid JSON                     | 400    | Bad Request              |
| Invalid Todo ID                  | 400    | Bad Request              |
| Todo doesn't exist               | 404    | Not Found                |
| Unsupported HTTP method          | 405    | Method Not Allowed       |
| Database/server error            | 500    | Internal Server Error    |
+----------------------------------+--------+--------------------------+


6. EXAMPLE IN GO

   import "net/http"

   // Successful request
   w.WriteHeader(http.StatusOK)

   // Resource created
   w.WriteHeader(http.StatusCreated)

   // Invalid request
   w.WriteHeader(http.StatusBadRequest)

   // Resource not found
   w.WriteHeader(http.StatusNotFound)

   // Internal server error
   w.WriteHeader(http.StatusInternalServerError)

+======================================================================+
| QUICK REVISION                                                       |
+======================================================================+
| 2xx = Success                                                        |
| 3xx = Redirection                                                    |
| 4xx = Client Error                                                   |
| 5xx = Server Error                                                   |
+======================================================================+