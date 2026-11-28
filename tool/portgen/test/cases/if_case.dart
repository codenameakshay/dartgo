class Box {
  final Object? value;
  Box(this.value);
}

int unwrap(Box b) {
  if (b.value case int n when n > 3) {
    return n;
  } else if (b.value case String s) {
    return s.length;
  }
  return 0;
}

String first(List<int> xs) {
  if (xs case [var a, ...]) return 'first $a';
  return 'empty';
}
