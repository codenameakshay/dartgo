enum E {
  v(() {
    Object? x = 0;
    if (x is int) {
      x.isEven;
    }
  });

  final void Function() f;
  const E(this.f);
}
