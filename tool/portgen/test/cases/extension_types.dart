extension type Meters(int value) {
  Meters operator +(Meters other) => Meters(value + other.value);
  bool get isZero => value == 0;
}

extension type const Id(String raw) {
  String show() => 'id:$raw';
}

int total(Meters a, Meters b) => (a + b).value;
