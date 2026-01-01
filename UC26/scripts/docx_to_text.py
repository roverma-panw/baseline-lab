import re
import sys
import zipfile

with zipfile.ZipFile(sys.argv[1]) as z:
    xml = z.read("word/document.xml").decode("utf-8")
for p in re.findall(r"<w:p>(.*?)</w:p>", xml):
    print("".join(re.findall(r"<w:t[^>]*>(.*?)</w:t>", p)))
