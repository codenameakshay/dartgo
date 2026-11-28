class _Private {
  static _Private get getter => _Private();
}

typedef Public = _Private;
final Public p = _Private();

void main() {
  var x = p;
  x = .getter;
  print(x);
}
