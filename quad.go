package piscine
import "github.com/01-edu/z01"
x = 5 (width), y = 3 (height)

Check: Is 5 <= 0? NO. Is 3 <= 0? NO. → Continue

ROW 1 (row = 1):
  COL 1: row==1? YES. col==1? YES. → Print 'o'
  COL 2: row==1? YES. col==1? NO. col==5? NO. → Print '-'
  COL 3: row==1? YES. col==1? NO. col==5? NO. → Print '-'
  COL 4: row==1? YES. col==1? NO. col==5? NO. → Print '-'
  COL 5: row==1? YES. col==1? NO. col==5? YES. → Print 'o'
  Print '\n' (newline)
  Result: o---o

ROW 2 (row = 2):
  COL 1: row==1? NO. row==3? NO. col==1? YES. → Print '|'
  COL 2: row==1? NO. row==3? NO. col==1? NO. col==5? NO. → Print ' '
  COL 3: row==1? NO. row==3? NO. col==1? NO. col==5? NO. → Print ' '
  COL 4: row==1? NO. row==3? NO. col==1? NO. col==5? NO. → Print ' '
  COL 5: row==1? NO. row==3? NO. col==1? NO. col==5? YES. → Print '|'
  Print '\n'
  Result: |   |

ROW 3 (row = 3):
  COL 1: row==1? NO. row==3? YES. col==1? YES. → Print 'o'
  COL 2: row==1? NO. row==3? YES. col==1? NO. col==5? NO. → Print '-'
  COL 3: row==1? NO. row==3? YES. col==1? NO. col==5? NO. → Print '-'
  COL 4: row==1? NO. row==3? YES. col==1? NO. col==5? NO. → Print '-'
  COL 5: row==1? NO. row==3? YES. col==1? NO. col==5? YES. → Print 'o'
  Print '\n'
  Result: o---o