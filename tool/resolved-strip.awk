# Drops the resolution lines of a resolved syntax tree dump, with the lines nested under
# them, so a dump of an unresolved parse can be compared with the analyzer's.
# A `type: X` line stays when X is one word followed by deeper lines that are not an
# alias: that is a child node (a NamedType), not a resolved type.
{ line[NR] = $0 }
END {
  skip = -1
  for (i = 1; i <= NR; i++) {
    l = line[i]
    match(l, /^ */); ind = RLENGTH; t = substr(l, ind + 1)
    if (skip >= 0 && ind > skip) continue
    skip = -1
    drop = t ~ /^(element|staticType|staticInvokeType|readElement|readType|writeElement|writeType|declaredFragment|matchedValueType|requiredType|patternTypeSchema|extendedType|constructorElement|correspondingParameter|resolvedUri|libraryImport|libraryExport|partInclude|isMap|type)(:|$)/ ||
      t ~ /^(typeArgumentTypes|tearOffTypeArgumentTypes)$/
    if (drop && t ~ /^type: [A-Z][A-Za-z]*$/ && i < NR) {
      n = line[i + 1]; match(n, /^ */); nind = RLENGTH
      if (nind > ind && substr(n, nind + 1) !~ /^alias:/) drop = 0
    }
    if (drop) { skip = ind; continue }
    print l
  }
}
