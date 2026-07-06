import re
content = open(r'C:\Users\hanq\projects\doc-devops\golang\practice\07_reflection_test.go', encoding='utf-8').read()
# Remove reflect import, keep only testing
content = content.replace('import (\n    "reflect"\n    "testing"\n)', 'import "testing"')
open(r'C:\Users\hanq\projects\doc-devops\golang\practice\07_reflection_test.go', 'w', encoding='utf-8').write(content)
print('fixed')
