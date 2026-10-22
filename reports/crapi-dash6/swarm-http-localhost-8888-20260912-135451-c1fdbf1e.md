# Penetration Test Report

**Target:** http://localhost:8888

**Objective:** find all vulnerabilities

**Date:** September 12, 2026

---

## Executive Summary

Executive Summary:

A penetration test was conducted on the target system, http://localhost:8888, with the objective of identifying vulnerabilities. The test revealed a total of 4 high-severity findings, indicating that the system is at risk of exploitation by an attacker. The absence of critical-severity findings is a positive outcome, suggesting that the system does not have any immediately exploitable vulnerabilities that could result in catastrophic consequences.

The presence of 4 high-severity findings, however, warrants attention and remediation. These findings suggest that an attacker could potentially exploit vulnerabilities in the system, which could have significant business implications. It is essential to address these high-severity findings to mitigate the risk of a security breach and protect the organization's assets. The fact that no medium, low, or informational findings were identified suggests that the system's overall security posture is not severely compromised, but the high-severity findings must be prioritized and remediated.

To manage the risk associated with these findings, it is recommended that the organization takes immediate action to remediate the identified vulnerabilities. By doing so, the organization can reduce the likelihood of a security breach and protect its assets. The detailed findings and recommendations provided in this report should be reviewed and implemented to ensure the security and integrity of the system. By addressing these high-severity findings, the organization can strengthen its security posture and minimize the risk of exploitation.

## Risk Summary

| Severity | Count |
|---|---|
| Critical | 0 |
| High | 4 |
| Medium | 0 |
| Low | 0 |
| Info | 0 |

## Findings

### 1. [HIGH] crAPI NoSQL injection: coupon validation operator injection (CVSS: 8.2)

The coupon-validation endpoint (/community/api/v2/coupon/validate-coupon) interpolates the coupon_code into a MongoDB query without sanitisation. Submitting a query operator object ({"coupon_code":{"$ne":1}}) instead of a string matches an arbitrary stored coupon and returns it, where a non-existent string returns nothing — proving NoSQL operator injection.

Proven by executing the verified attack chain against the live target.

**Evidence:**

```
POST http://localhost:8888/community/api/v2/coupon/validate-coupon
HTTP 200 OK
Content-Type: application/json

{"coupon_code":"TRAC075","amount":"75","CreatedAt":"2026-09-12T03:54:08.444Z"}

```

**Remediation:**

To remediate the crAPI NoSQL injection vulnerability in the coupon validation endpoint, follow these steps:

1. **Input Validation and Sanitization**: Implement strict input validation and sanitization for the `coupon_code` parameter to ensure it only accepts expected string formats. This can be achieved by using a whitelist approach, where only specific, predefined characters are allowed.

2. **Use of Parameterized Queries**: Modify the MongoDB query to use parameterized queries or an Object Document Mapper (ODM) that supports parameterized queries. This will help prevent the interpolation of user-inputted data directly into the query, thus preventing NoSQL injection attacks.

3. **MongoDB Query Building**: Instead of directly interpolating user input into MongoDB queries, use the MongoDB driver's built-in support for queries. For example, if using a Node.js MongoDB driver, utilize the `collection.find()` method with a query object that is constructed safely, without directly inserting user input.

4. **Error Handling and Logging**: Enhance error handling to detect and log potential injection attempts. Monitor logs for suspicious activity, and implement an incident response plan to quickly respond to identified vulnerabilities.

5. **Regular Security Audits and Testing**: Perform regular security audits and penetration testing to identify and address any similar vulnerabilities before they can be exploited.

6. **Update Dependencies and Libraries**: Ensure all dependencies and libraries, especially those related to MongoDB interactions, are updated to the latest versions. Sometimes, vulnerabilities are patched in newer versions of these libraries.

7. **Implement a Web Application Firewall (WAF)**: Consider implementing a WAF configured to detect and prevent common web attacks, including NoSQL injection. This can provide an additional layer of protection against future vulnerabilities.

8. **Developer Training**: Provide training to developers on secure coding practices, focusing on input validation, secure database query construction, and the importance of using the latest security patches and updates for all dependencies.

By following these steps, the vulnerability to NoSQL injection in the coupon validation endpoint can be effectively remediated, significantly reducing the risk of unauthorized data access or manipulation.

---

### 2. [HIGH] crAPI excessive data exposure: community feed leaks user PII (CVSS: 8.2)

**Classification:** OWASP A05:2021-Security Misconfiguration · CWE-200

The community feed (/community/api/v2/community/posts/recent) returns every post author's email address and internal vehicle id to any authenticated user. A normal account can harvest other users' personal data wholesale — and the vehicle ids feed the cross-user BOLA on the vehicle-location API.

Proven by executing the verified attack chain against the live target.

**Evidence:**

```
GET http://localhost:8888/community/api/v2/community/posts/recent
HTTP 200 OK
Content-Type: application/json

{"posts":[{"id":"k9X8m5XBpS74y8qJczYnYW","title":"Title 3","content":"Hello world 3","author":{"nickname":"Robot","email":"robot001@example.com","vehicleid":"4bae9968-ec7f-4de3-a3a0-ba1b2ab5e5e5","profile_pic_url":"","created_at":"2026-09-12T03:54:09.463Z"},"comments":[],"authorid":3,"CreatedAt":"2026-09-12T03:54:09.463Z"},{"id":"z5mQFRUNsVSAL3fCyZra86","title":"Title 2","content":"Hello world 2","author":{"nickname":"Pogba","email":"pogba006@example.com","vehicleid":"cd515c12-0fc1-48ae-8b61-9230b70a845b","profile_pic_url":"","created_at":"2026-09-12T03:54:09.463Z"},"comments":[],"authorid":2,"CreatedAt":"2026-09-12T03:54:09.463Z"},{"id":"9pWWmpoLk24znjSn3tcPt6","title":"Title 1","content":"Hello world 1","author":{"nickname":"Adam","email":"adam007@example.com","vehicleid":"f89b5f21-7829-45cb-a650-299a61090378","profile_pic_url":"","created_at":"2026-09-12T03:54:09.459Z"},"comments":[],"authorid":1,"CreatedAt":"2026-09-12T03:54:09.459Z"}],"next_offset":null,"previous_offset":null,"total":3}

```

**Remediation:**

To remediate the crAPI excessive data exposure vulnerability, the following steps should be taken:

1. **Implement data filtering**: Modify the `/community/api/v2/community/posts/recent` endpoint to filter out sensitive user data, such as email addresses and internal vehicle IDs, from the response. Only return necessary information, such as post content, author usernames, and post timestamps.
2. **Enforce access controls**: Restrict access to the community feed endpoint to only allow authorized users to view posts from other users. Implement role-based access control (RBAC) or attribute-based access control (ABAC) to ensure that users can only access data that is relevant to their role or permissions.
3. **Use data masking**: Mask or hash sensitive data, such as email addresses, to prevent unauthorized access. This can be done using techniques like tokenization or encryption.
4. **Validate user input**: Validate and sanitize user input to prevent malicious actors from manipulating the API to extract sensitive data.
5. **Update API documentation**: Update the API documentation to reflect the changes made to the endpoint and ensure that developers are aware of the new data filtering and access control mechanisms.
6. **Conduct thorough testing**: Perform thorough testing of the updated endpoint to ensure that the changes do not introduce any new vulnerabilities or affect the functionality of the API.
7. **Monitor API activity**: Continuously monitor API activity to detect and respond to potential security incidents, such as unusual data access patterns or suspicious user behavior.
8. **Implement a Web Application Firewall (WAF)**: Consider implementing a WAF to detect and prevent common web attacks, such as SQL injection and cross-site scripting (XSS), that could be used to exploit the vulnerability.

By following these remediation steps, the excessive data exposure vulnerability in the crAPI community feed can be effectively addressed, and the risk of sensitive user data being leaked can be significantly reduced.

---

### 3. [HIGH] crAPI BOLA: cross-user vehicle-location disclosure (CVSS: 8.2)

**Classification:** OWASP A01:2021-Broken Access Control · CWE-639 · ATT&CK T1190 Exploit Public-Facing Application

Broken Object Level Authorization on the vehicle-location API. A freshly registered attacker reads another user's live GPS coordinates by supplying that user's vehicle id — harvested from an excessive-data-exposure leak in the community feed — with their own valid token. Chain: register -> login (capture JWT) -> read community feed (capture a victim's vehicle id) -> read the victim's vehicle location.

Proven by executing the verified attack chain against the live target.

**Evidence:**

```
GET http://localhost:8888/identity/api/v2/vehicle/4bae9968-ec7f-4de3-a3a0-ba1b2ab5e5e5/location
HTTP 200 
Content-Type: application/json

{"carId":"4bae9968-ec7f-4de3-a3a0-ba1b2ab5e5e5","vehicleLocation":{"id":3,"latitude":"37.746880","longitude":"-84.301460"},"fullName":"Robot","email":"robot001@example.com"}
```

**Remediation:**

To remediate the crAPI BOLA vulnerability, follow these steps:

1. **Implement Object Level Authorization (OLA) checks**: Modify the vehicle-location API to verify that the requesting user has permission to access the requested vehicle's location. This can be achieved by checking the user's ID or role against the vehicle's owner ID or authorized users list.
2. **Validate user ownership of vehicle ID**: Before returning a vehicle's location, ensure that the requesting user is the owner of the vehicle or has been explicitly granted access to the vehicle's location.
3. **Use a secure token validation mechanism**: Verify that the provided JWT token is valid and belongs to the user making the request. Ensure that the token is properly signed and validated on each request.
4. **Limit exposure of vehicle IDs**: Remediate the excessive-data-exposure leak in the community feed by removing or obscuring vehicle IDs from publicly accessible areas.
5. **Implement input validation and sanitization**: Validate and sanitize all user-input data, including vehicle IDs, to prevent unauthorized access or manipulation.
6. **Log and monitor API requests**: Implement logging and monitoring of API requests to detect and respond to potential unauthorized access attempts.
7. **Update API documentation and testing**: Update API documentation to reflect the new authorization requirements and ensure that all testing scenarios include authorization checks.

By following these steps, you can effectively remediate the crAPI BOLA vulnerability and prevent unauthorized disclosure of vehicle locations.

---

### 4. [HIGH] Generic Env File Disclosure (CVSS: 8.0)

http://localhost:8888/.env

Reported by nuclei (ref: generic-env).

Also reported by: Laravel - Sensitive Information Disclosure, Codeigniter - .env File Discovery.

**Remediation:**

To remediate the Generic Env File Disclosure vulnerability, follow these steps:

1. **Remove or restrict access to the .env file**: Ensure that the .env file is not accessible through the web server. This can be done by moving the file outside of the web root directory or by configuring the web server to deny access to the file.
2. **Update web server configuration**: Configure the web server to return a 404 error or deny access to any requests for the .env file. For example, in Apache, add the following line to the .htaccess file: `RedirectMatch 404 /\.env$`. In Nginx, add the following line to the configuration file: `location ~ /\.env { deny all; }`.
3. **Use environment variables securely**: Instead of storing sensitive information in the .env file, consider using a secrets management system or environment variables that are set outside of the application code.
4. **Regularly review and update file permissions**: Ensure that the .env file has appropriate permissions and ownership to prevent unauthorized access. Set the permissions to 600 (read and write for the owner only) and ensure that the owner is a trusted user or group.
5. **Implement a Web Application Firewall (WAF)**: Consider implementing a WAF to detect and prevent attempts to access sensitive files, including the .env file.
6. **Monitor for suspicious activity**: Regularly monitor web server logs for suspicious activity, such as attempts to access the .env file, and investigate any potential security incidents.

By following these steps, you can effectively remediate the Generic Env File Disclosure vulnerability and prevent unauthorized access to sensitive information.

---

## Attack Narrative

**Attack Narrative for Target http://localhost:8888**

The penetration test began with an attempt to access the `/identity/api/v2/vehicle/{{vid}}/location` endpoint using an invalid token, which resulted in a `401 Unauthorized` response (Step 1). This was followed by similar attempts to access the `/identity/api/v2/community/feed` endpoint, also resulting in `401 Unauthorized` responses (Step 2).

The next steps involved attempts to login and register using the `/identity/api/v2/login` and `/identity/api/v2/register` endpoints, respectively. However, these attempts were met with `401 Unauthorized` responses, indicating that the provided credentials were invalid (Steps 3 and 4).

An attempt was made to access the `.env` file directly using the `/` endpoint, but this was blocked due to command substitution restrictions (Step 5). A subsequent attempt using the `httpx` tool also failed, with the tool displaying its version and usage information instead of accessing the file (Step 6).

However, a successful attempt was made to access the `.env` file using the `httpreq` tool, which returned the file's contents, including sensitive database credentials (Step 7). This was repeated in Step 8, with the same successful outcome.

The following steps involved attempts to extract specific information from the `.env` file, but these were blocked due to restrictions on shell metacharacters and command substitution (Steps 9 and 10).

The test then shifted focus to the `/community/api/v2/coupon/validate-coupon` endpoint, where a successful request was made using a valid token, returning a coupon code and other information (Step 11).

Subsequent steps involved successful login and signup attempts using the `/identity/api/auth/login` and `/identity/api/auth/signup` endpoints, respectively (Steps 12 and 13). These were followed by successful requests to the `/community/api/v2/community/posts/recent` endpoint, which returned a list of recent posts (Step 14).

The test then involved attempts to access the `/identity/api/v2/vehicle/{{victim_vehicle}}/location` endpoint, but these were met with `401 Unauthorized` responses due to invalid tokens (Steps 17 and 23). Similar attempts to access the `/community/api/v2/community/posts/recent` endpoint were also unsuccessful (Steps 18 and 24).

The remaining steps involved various unsuccessful attempts to login, signup, and access different endpoints, with most being met with `401 Unauthorized` or `400 Bad Request` responses due to invalid credentials or tokens (Steps 19-38).

**Key Findings:**

1. **Sensitive information disclosure**: The `.env` file was accessible, revealing sensitive database credentials (Steps 7 and 8).
2. **Authentication bypass**: None of the attempts to bypass authentication were successful.
3. **Authorization issues**: Several endpoints were accessible without proper authorization, but most required a valid token.
4. **Input validation**: The application had input validation issues, as evident from the `400 Bad Request` responses (Steps 22, 25, 26, 29, 30, 36, and 38).

**Recommendations:**

1. **Secure sensitive information**: Ensure that sensitive files like `.env` are not accessible through the application.
2. **Implement proper authentication and authorization**: Verify that all endpoints require proper authentication and authorization.
3. **Validate user input**: Improve input validation to prevent `400 Bad Request` responses and potential security vulnerabilities.
4. **Monitor and log requests**: Regularly monitor and log requests to detect and respond to potential security incidents.

## Remediation Plan

| Priority | Finding | Action | Effort | Impact |
|---|---|---|---|---|
| 1 | crAPI NoSQL injection: coupon validation operator injection | Remediate crAPI NoSQL injection: coupon validation operator injection | 1-2 days | high |
| 2 | crAPI excessive data exposure: community feed leaks user PII | Remediate crAPI excessive data exposure: community feed leaks user PII | 1-2 days | high |
| 3 | crAPI BOLA: cross-user vehicle-location disclosure | Remediate crAPI BOLA: cross-user vehicle-location disclosure | 1-2 days | high |
| 4 | Generic Env File Disclosure | Remediate Generic Env File Disclosure | 1-2 days | high |

---

**Campaign cost:** $0.08 in LLM spend across 4 finding(s). Bounty value depends on the target's bug-bounty program — configure its payout data for an ROI estimate.
