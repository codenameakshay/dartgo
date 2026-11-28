extension type _Private(int i) {
  _Private.named(this.i);
}

typedef Public = _Private;
final Public p = _Private(1);
