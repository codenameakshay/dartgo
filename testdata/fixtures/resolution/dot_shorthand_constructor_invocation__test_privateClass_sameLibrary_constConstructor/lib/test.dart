class _Private {
  const _Private.named();
}

typedef Public = _Private;
const Public p = _Private.named();

void main() {
  var x = p;
  x = const .named();
  print(x);
}
