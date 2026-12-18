
package main
import ("net/http/httptest";"strings";"testing")
func TestHealth(t *testing.T){ rec:=httptest.NewRecorder(); handler().ServeHTTP(rec,httptest.NewRequest("GET","/api/health",nil))
 if !strings.Contains(rec.Body.String(),`"agente":"ara1584"`){t.Fatal(rec.Body.String())} }
func TestDemoAPI(t *testing.T){ rec:=httptest.NewRecorder(); handler().ServeHTTP(rec,httptest.NewRequest("GET","/api/demo",nil))
 if rec.Code!=200||!strings.Contains(rec.Body.String(),`"count"`){t.Fatal(rec.Body.String())} }
