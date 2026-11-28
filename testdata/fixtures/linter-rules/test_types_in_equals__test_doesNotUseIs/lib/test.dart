class C {
  int? x;

  @override
  bool operator ==(Object other) {
    C otherC = other as C;
    return otherC.x == x;
  }
}
