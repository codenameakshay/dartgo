String bar(int n) => '-' * n;

String join(List<String> xs, int n) {
  var sb = StringBuffer();
  for (var i = 0; i < xs.length; i++) {
    sb.write(xs[i]);
    sb.write(' ' * n);
  }
  return sb.toString();
}

String describe(int? n, bool b) => 'n=$n b=$b ${n ?? 'none'}';

int compareStrings(String a, String b) => a.compareTo(b);
