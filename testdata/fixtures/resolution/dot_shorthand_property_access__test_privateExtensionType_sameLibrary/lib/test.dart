extension type _Private(int i) {
  static _Private get getter => _Private(0);
}

typedef Public = _Private;
final Public p = _Private(1);

void main() {
  var x = p;
  x = .getter;
  print(x);
}
