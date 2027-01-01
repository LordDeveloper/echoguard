package tui

type DiagnosticRow struct{ Label, Value, Color string }
type DiagnosticSection struct{ Title string; Rows []DiagnosticRow }

// DiagnosticLines is shared by the terminal menu and noninteractive command.
func DiagnosticLines(sections []DiagnosticSection,w int)[]string{
 var lines []string
 for _,sec:=range sections{
  if len(lines)>0{lines=append(lines,"")}
  lines=append(lines,heading(clipCell(sec.Title,w)))
  var rows []tableRow
  for _,r:=range sec.Rows{rows=append(rows,tableRow{r.Label,r.Value,r.Color})}
  lines=append(lines,infoTable(rows,w)...)
 }
 return lines
}
