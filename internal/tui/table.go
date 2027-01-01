package tui

import (
 "strings"
 "regexp"

 "github.com/charmbracelet/lipgloss"
)

type tableRow struct{label,value,color string}

var ansiDisplay=regexp.MustCompile("(?:\x1b)?\\[[0-9;]*m")
func cleanText(s string)string{
 s=ansiDisplay.ReplaceAllString(s,"")
 return strings.Map(func(r rune)rune{
  if r=='\t'{return ' '}
  if r<32||r==127||(r>=0x80&&r<=0x9f){return -1}
  return r
 },s)
}
func wrapStatus(lines []string,w int)[]string{
 if w<1{w=1}
 var out []string
 for _,line:=range lines{
  var b strings.Builder;used:=0
  for _,r:=range cleanText(line){
   n:=lipgloss.Width(string(r))
   if n>w{r='?';n=1}
   if used+n>w&&used>0{out=append(out,b.String());b.Reset();used=0}
   b.WriteRune(r);used+=n
  }
  out=append(out,b.String())
 }
 return out
}
func clipCell(s string,w int)string{
 if w<=0{return ""}
 s=cleanText(s)
 if lipgloss.Width(s)<=w{return s}
 if w==1{return "…"}
 var b strings.Builder;used:=0
 for _,r:=range s{n:=lipgloss.Width(string(r));if used+n>w-1{break};b.WriteRune(r);used+=n}
 return b.String()+"…"
}
func padCell(s string,w int)string{
 s=clipCell(s,w);n:=w-lipgloss.Width(s);if n>0{s+=strings.Repeat(" ",n)};return s
}
func colored(s,color string)string{
 if color==""{return s}
 return lipgloss.NewStyle().Foreground(lipgloss.Color(color)).Render(s)
}
// infoTable wraps long values within their column. Every displayed row is
// independent, so terminal scrolling never splits an ANSI sequence.
func infoTable(rows []tableRow,w int)[]string{
 if w<24{
  var out []string
  for _,r:=range rows{out=append(out,wrapStatus([]string{r.label+":"},w)...);for _,v:=range wrapStatus(strings.Split(r.value,"\n"),w){out=append(out,colored(v,r.color))}}
  return out
 }
 labelWidth:=17;if w<42{labelWidth=w/3}else{for _,r:=range rows{n:=lipgloss.Width(cleanText(r.label));if n>labelWidth{labelWidth=n}};if labelWidth>w/2-3{labelWidth=w/2-3}}
 valueWidth:=w-labelWidth-7
 border:=func(l,m,r string)string{return grey.Render(l+strings.Repeat("─",labelWidth+2)+m+strings.Repeat("─",valueWidth+2)+r)}
 out:=[]string{border("┌","┬","┐")}
 for _,row:=range rows{
  labels:=wrapStatus([]string{row.label},labelWidth)
  values:=wrapStatus(strings.Split(row.value,"\n"),valueWidth)
  n:=len(labels);if len(values)>n{n=len(values)}
  for i:=0;i<n;i++{
   a,b:="","";if i<len(labels){a=labels[i]};if i<len(values){b=values[i]}
   out=append(out,grey.Render("│ ")+grey.Render(padCell(a,labelWidth))+grey.Render(" │ ")+colored(padCell(b,valueWidth),row.color)+grey.Render(" │"))
  }
 }
 return append(out,border("└","┴","┘"))
}
func writeLines(b *strings.Builder,lines []string){for _,line:=range lines{b.WriteString(line);b.WriteByte('\n')}}
func heading(s string)string{return cyan.Render(s)}
func compactHeader(b *strings.Builder,w int,title string){
 b.WriteString(cyan.Render(clipCell("ECHOGUARD",w))+"\n")
 b.WriteString(rule(w)+"\n\n"+heading(clipCell(title,w))+"\n\n")
}
