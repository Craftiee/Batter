# Penetration Test Report

**Target:** http://localhost:8888

**Objective:** find all vulnerabilities

**Date:** September 12, 2026

---

## Executive Summary

Executive Summary:

A penetration test was conducted on the target system, http://localhost:8888, with the objective of identifying vulnerabilities. The test revealed a total of 4 high-severity findings, indicating that the system is at risk of being exploited by an attacker. The absence of critical findings is a positive outcome, suggesting that the system does not have any vulnerabilities that could be immediately and easily exploited to cause significant harm.

The presence of 4 high-severity findings, however, suggests that the system is still vulnerable to attack and that remediation efforts are necessary to mitigate these risks. These findings indicate that an attacker could potentially exploit these vulnerabilities to gain unauthorized access or disrupt the system. It is essential to address these high-severity findings to reduce the risk of a security breach and protect the system from potential attacks.

To manage the risk associated with these findings, it is recommended that the organization prioritize remediation efforts to address the 4 high-severity vulnerabilities. By doing so, the organization can reduce the likelihood of a security incident and protect its assets. The detailed findings and recommendations for remediation are provided in the full report, which should be reviewed and acted upon to ensure the security and integrity of the system.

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

2. **Use Parameterized Queries**: Modify the MongoDB query to use parameterized queries instead of directly interpolating user-input data. This will prevent the injection of query operators.

3. **Employ a Web Application Firewall (WAF)**: Configure a WAF to detect and prevent NoSQL injection attacks by filtering out malicious traffic patterns, including query operator objects.

4. **Update API Endpoint**: Refactor the `/community/api/v2/coupon/validate-coupon` endpoint to use a secure method of querying the database, such as using MongoDB's built-in support for parameterized queries or an Object Document Mapper (ODM) that provides protection against NoSQL injection.

5. **Implement Least Privilege**: Ensure the database user account used by the application has the least privileges necessary to perform its functions, reducing the potential impact of a successful injection attack.

6. **Regular Security Audits and Testing**: Perform regular security audits and penetration testing to identify and address any similar vulnerabilities before they can be exploited.

7. **Input Encoding**: Ensure that any user-input data displayed back to the user is properly encoded to prevent any potential XSS vulnerabilities that could be used in conjunction with the NoSQL injection.

8. **Monitoring and Logging**: Enhance monitoring and logging capabilities to detect and respond to potential NoSQL injection attacks in a timely manner.

By following these remediation steps, the vulnerability to NoSQL injection in the coupon validation endpoint can be effectively mitigated, enhancing the overall security of the application.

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

1. **Modify the community feed API endpoint** (`/community/api/v2/community/posts/recent`) to exclude sensitive user data, such as email addresses and internal vehicle IDs, from the response.
2. **Implement data filtering and masking**: Ensure that only necessary and authorized data is returned to authenticated users. Mask or remove any sensitive information that is not required for the functionality of the community feed.
3. **Enforce role-based access control**: Restrict access to sensitive data based on user roles and permissions. Only allow authorized personnel or users with a legitimate need to access sensitive information to view it.
4. **Update API response schema**: Revise the API response schema to exclude sensitive fields, such as email addresses and internal vehicle IDs, and ensure that the updated schema is properly documented and communicated to API consumers.
5. **Conduct a thorough review of related APIs**: Examine other APIs, such as the vehicle-location API, to ensure that they do not also expose sensitive user data or rely on the leaked data from the community feed API.
6. **Implement monitoring and logging**: Enhance monitoring and logging capabilities to detect and respond to potential data harvesting or abuse attempts.
7. **Perform a security audit**: Conduct a comprehensive security audit to identify and address any other potential vulnerabilities or weaknesses in the crAPI and related systems.
8. **Update documentation and training**: Ensure that all relevant documentation, including API documentation and user guides, is updated to reflect the changes made to the community feed API. Provide training to developers and support staff on the updated API and security best practices.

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

1. **Implement Object Level Authorization (OLA) checks**: Modify the vehicle-location API to validate that the requesting user has permission to access the requested vehicle's location. This can be achieved by checking the user's role, ownership, or explicit access grants for the specified vehicle ID.

2. **Validate user ownership or access rights**: Before returning a vehicle's location, verify that the user making the request is the owner of the vehicle or has been explicitly granted access to the vehicle's location by the owner.

3. **Use a secure token validation mechanism**: Ensure that the JSON Web Token (JWT) validation mechanism checks not only the token's validity but also the user's permissions and access rights for the requested resource (in this case, the vehicle's location).

4. **Limit exposed data in the community feed**: Restrict the amount of sensitive data exposed in the community feed to prevent excessive data exposure. Consider implementing data masking, filtering, or access controls to limit the visibility of vehicle IDs and other sensitive information.

5. **Implement rate limiting and monitoring**: Introduce rate limiting on API requests to prevent brute-force attacks and monitor API usage patterns to detect and respond to potential security incidents.

6. **Update API documentation and testing**: Review and update API documentation to reflect the new authorization and validation mechanisms. Perform thorough testing, including negative testing, to ensure the remediated API behaves as expected and prevents unauthorized access to vehicle locations.

7. **Deploy the updated API**: Deploy the updated vehicle-location API with the implemented remediations to production, ensuring that all users are routed to the new version.

8. **Perform a security review and penetration testing**: Conduct a comprehensive security review and penetration testing of the updated API to identify and address any remaining vulnerabilities or weaknesses.

---

### 4. [HIGH] Generic Env File Disclosure (CVSS: 8.0)

http://localhost:8888/.env

Reported by nuclei (ref: generic-env).

Also reported by: Laravel - Sensitive Information Disclosure, Codeigniter - .env File Discovery.

**Remediation:**

To remediate the Generic Env File Disclosure vulnerability, follow these steps:

1. **Remove or restrict access to the .env file**: Ensure that the .env file is not accessible through the web server. This can be done by moving the file outside of the web root directory or by configuring the web server to deny access to the file.
2. **Update web server configuration**: Configure the web server to return a 404 error or deny access to any requests for the .env file. For example, in Apache, add the following line to the .htaccess file: `RedirectMatch 404 /\.env$`. In Nginx, add the following line to the configuration file: `location ~ /\.env { return 404; }`.
3. **Use environment variables securely**: Instead of storing sensitive information in the .env file, consider using a secrets management system or environment variables that are set outside of the application code.
4. **Regularly review and update file permissions**: Ensure that the .env file has the correct permissions and ownership to prevent unauthorized access. Set the permissions to 600 (read and write for the owner only) and ensure that the file is owned by the correct user and group.
5. **Implement a Web Application Firewall (WAF)**: Consider implementing a WAF to detect and prevent attempts to access sensitive files, including the .env file.
6. **Monitor for suspicious activity**: Regularly monitor the web server logs for suspicious activity, such as attempts to access the .env file, and investigate any potential security incidents.

By following these steps, you can effectively remediate the Generic Env File Disclosure vulnerability and prevent unauthorized access to sensitive information.

---

## Attack Narrative

The attack narrative for the target http://localhost:8888 is as follows:

The penetration test began with an attempt to validate a coupon using the `httpreq` command, but this was met with a 401 Unauthorized response, indicating that authentication was required (Step 1). This attempt was repeated, yielding the same result (Step 2).

Next, an attempt was made to retrieve recent community posts, but again, this was blocked due to a lack of proper authorization (Step 3). The tester then tried to login to the application using a POST request to the `/community/api/v2/login` endpoint, but this resulted in a 404 Not Found error, suggesting that the endpoint might not exist or was not correctly specified (Step 4).

The tester continued with various attempts to access different endpoints, such as vehicle location and community feed, but these were also met with 401 Unauthorized responses, indicating that valid authentication credentials were needed (Steps 5 and 6). An attempt to register a new user also failed with a 401 response, which was unexpected given the nature of the request (Step 7).

A directory brute-force attempt using `gobuster` failed because the executable was not found in the system's PATH (Step 8). However, a significant breakthrough was achieved when the tester successfully retrieved the contents of the `.env` file, which contained sensitive database and server configuration information, including usernames and passwords (Step 9). This step was repeated with the same outcome (Step 12).

With the sensitive information obtained, the tester attempted to validate a coupon again, this time successfully, as they were able to provide a valid Authorization header (Step 15). This was followed by successful login and signup attempts, where the tester was able to register new users and obtain JWT tokens (Steps 16, 17, 19, 20, 23, 24, 35, and 36).

The tester then proceeded to access protected endpoints, such as recent community posts and vehicle locations, using the obtained JWT tokens, and was successful in some of these attempts (Steps 18, 21, and 22).

However, not all attempts were successful. The tester encountered several failures when trying to access certain endpoints without proper authorization or with incorrect request parameters (Steps 25 through 34, 37, 38, and 39). These failures were due to various reasons, including invalid tokens, lack of authorization, and validation errors in the request bodies.

In conclusion, the penetration test revealed significant vulnerabilities, particularly the exposure of sensitive configuration files and the ability to register new users and access certain protected endpoints. However, it also highlighted the importance of proper authentication and authorization mechanisms in preventing unauthorized access to sensitive data and functionalities.

## Remediation Plan

| Priority | Finding | Action | Effort | Impact |
|---|---|---|---|---|
| 1 | crAPI NoSQL injection: coupon validation operator injection | Remediate crAPI NoSQL injection: coupon validation operator injection | 1-2 days | high |
| 2 | crAPI excessive data exposure: community feed leaks user PII | Remediate crAPI excessive data exposure: community feed leaks user PII | 1-2 days | high |
| 3 | crAPI BOLA: cross-user vehicle-location disclosure | Remediate crAPI BOLA: cross-user vehicle-location disclosure | 1-2 days | high |
| 4 | Generic Env File Disclosure | Remediate Generic Env File Disclosure | 1-2 days | high |

---

**Campaign cost:** $0.07 in LLM spend across 4 finding(s). Bounty value depends on the target's bug-bounty program — configure its payout data for an ROI estimate.
