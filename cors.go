// Copyright 2015 Husobee Associates, LLC.  All rights reserved.
// Use of this source code is governed by The MIT License, which
// can be found in the LICENSE file included.

package vestigo

import (
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"
)

// CorsAccessControl - Default implementation of Cors
type CorsAccessControl struct {
	AllowOrigin      []string
	AllowCredentials bool
	ExposeHeaders    []string
	MaxAge           time.Duration
	AllowMethods     []string
	AllowHeaders     []string
}

// Merge - Merge the values of one CORS policy into 'this' one
func (c *CorsAccessControl) Merge(c2 *CorsAccessControl) *CorsAccessControl {
	result := new(CorsAccessControl)
	if c != nil {
		if c2 == nil {
			result.AllowOrigin = c.AllowOrigin
			result.AllowCredentials = c.AllowCredentials
			result.ExposeHeaders = c.ExposeHeaders
			result.MaxAge = c.MaxAge
			result.AllowMethods = c.AllowMethods
			result.AllowHeaders = c.AllowHeaders
			return result
		}

		if allowOrigin := c2.AllowOrigin; len(allowOrigin) != 0 {
			result.AllowOrigin = append(c.AllowOrigin, c2.AllowOrigin...)
		} else {
			result.AllowOrigin = c.AllowOrigin
		}
		if allowCredentials := c2.AllowCredentials; allowCredentials == true {
			result.AllowCredentials = c2.AllowCredentials
		} else {
			result.AllowCredentials = c.AllowCredentials
		}
		if exposeHeaders := c2.ExposeHeaders; len(exposeHeaders) != 0 {
			h := append(c.ExposeHeaders, c2.ExposeHeaders...)
			seen := map[string]bool{}
			for i, x := range h {
				if seen[strings.ToLower(x)] {
					continue
				}
				seen[strings.ToLower(x)] = true
				result.ExposeHeaders = append(result.ExposeHeaders, h[i])
			}
		} else {
			result.ExposeHeaders = c.ExposeHeaders
		}
		if maxAge := c2.MaxAge; maxAge.Seconds() != 0 {
			result.MaxAge = c2.MaxAge
		} else {
			result.MaxAge = c.MaxAge
		}
		if allowMethods := c2.AllowMethods; len(allowMethods) != 0 {
			h := append(c.AllowMethods, allowMethods...)
			seen := map[string]bool{}
			for i, x := range h {
				if seen[x] {
					continue
				}
				seen[x] = true
				result.AllowMethods = append(result.AllowMethods, h[i])
			}
		} else {
			result.AllowMethods = c.AllowMethods
		}
		if allowHeaders := c2.AllowHeaders; len(allowHeaders) != 0 {
			h := append(c.AllowHeaders, c2.AllowHeaders...)
			seen := map[string]bool{}
			for i, x := range h {
				if seen[strings.ToLower(x)] {
					continue
				}
				seen[strings.ToLower(x)] = true
				result.AllowHeaders = append(result.AllowHeaders, h[i])
			}
		} else {
			result.AllowHeaders = c.AllowHeaders
		}
	}
	return result
}

// corsPreflight - perform CORS preflight against the CORS policy for a given resource
func corsPreflight(gcors *CorsAccessControl, lcors *CorsAccessControl, allowedMethods string, w http.ResponseWriter, r *http.Request) error {

	cors := gcors.Merge(lcors)

	if origin := r.Header.Get("Origin"); cors != nil && origin != "" {
		// validate origin is in list of acceptable allow-origins
		allowedOrigin := false
		allowedOriginExact := false
		for _, v := range cors.AllowOrigin {
			if v == origin {
				w.Header().Add("Access-Control-Allow-Origin", origin)
				allowedOriginExact = true
				allowedOrigin = true
				break
			}
		}
		if !allowedOrigin {
			for _, v := range cors.AllowOrigin {
				if v == "*" {
					w.Header().Add("Access-Control-Allow-Origin", v)
					allowedOrigin = true
					break
				}
			}
		}

		if !allowedOrigin {
			// other option headers needed
			w.WriteHeader(http.StatusOK)
			w.Write([]byte(""))
			return errors.New("quick cors end")

		}

		// if the request includes access-control-request-method
		if method := r.Header.Get("Access-Control-Request-Method"); method != "" {
			// if there are no cors settings for this resource, use the allowedMethods,
			// if there are settings for cors, use those
			responseMethods := []string{}
			if methods := cors.AllowMethods; len(methods) != 0 {
				for _, x := range methods {
					if x == method {
						responseMethods = append(responseMethods, x)
					}
				}
			} else {
				for _, x := range strings.Split(allowedMethods, ", ") {
					if x == method {
						responseMethods = append(responseMethods, x)
					}
				}
			}
			if len(responseMethods) > 0 {
				w.Header().Add("Access-Control-Allow-Methods", strings.Join(responseMethods, ", "))
			} else {
				// other option headers needed
				w.WriteHeader(http.StatusOK)
				w.Write([]byte(""))
				return errors.New("quick cors end")
			}
		}

		// if allow credentials is allowed on this resource respond with true
		if allowCredentials := cors.AllowCredentials; allowedOriginExact && allowCredentials {
			w.Header().Add("Access-Control-Allow-Credentials", "true")
		}

		if exposeHeaders := cors.ExposeHeaders; len(exposeHeaders) != 0 {
			// if we have expose headers, send them
			w.Header().Add("Access-Control-Expose-Headers", strings.Join(exposeHeaders, ", "))
		}
		if maxAge := cors.MaxAge; maxAge.Seconds() != 0 {
			// optional, if we have a max age, send it
			sec := fmt.Sprint(int64(maxAge.Seconds()))
			w.Header().Add("Access-Control-Max-Age", sec)
		}

		if header := r.Header.Get("Access-Control-Request-Headers"); header != "" {
			header = strings.Replace(header, " ", "", -1)
			requestHeaders := strings.Split(header, ",")

			allowHeaders := cors.AllowHeaders

			goodHeaders := []string{}

			for _, x := range requestHeaders {
				for _, y := range allowHeaders {
					if strings.ToLower(x) == strings.ToLower(y) {
						goodHeaders = append(goodHeaders, x)
						break
					}
				}
			}

			if len(goodHeaders) > 0 {
				w.Header().Add("Access-Control-Allow-Headers", strings.Join(goodHeaders, ", "))
			}
		}
	}
	return nil
}
