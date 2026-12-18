
package main
import ("fmt";"strings")
func chartSVG() string {
 res:=analyze(demoBookings()); max:=1.0
 for _,i:=range res.Items { if i.Value>max {max=i.Value} }
 var b strings.Builder
 h:=90+len(res.Items)*44
 fmt.Fprintf(&b,`<svg xmlns="http://www.w3.org/2000/svg" width="980" height="%d" viewBox="0 0 980 %d"><rect width="100%%" height="100%%" fill="#0b1120"/><text x="20" y="36" fill="#f1f5f9" font-size="22" font-family="sans-serif">ARA 1584 — Tourism Consumer Guide</text>`,h,h)
 for idx,i:=range res.Items { w:=int(520*i.Value/max); y:=52+idx*44
  fmt.Fprintf(&b,`<text x="20" y="%d" fill="#e2e8f0" font-size="15">%s</text><rect x="300" y="%d" width="%d" height="24" rx="7" fill="#38bdf8"/><text x="%d" y="%d" fill="#e2e8f0" font-size="15">%.2f</text>`,y+18,i.Label,y,w,312+w,y+18,i.Value) }
 b.WriteString("</svg>\n"); return b.String() }
