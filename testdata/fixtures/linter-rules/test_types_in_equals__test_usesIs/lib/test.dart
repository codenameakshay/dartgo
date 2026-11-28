class C {
  int? x;

  @override
  bool operator ==(Object other) {
    if (identical(this, other)) {
      return true;
    }
    return other is C && this.x == other.x;
  }
}
