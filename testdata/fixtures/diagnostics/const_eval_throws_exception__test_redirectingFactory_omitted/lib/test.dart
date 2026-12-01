class D {
  const factory D([int x]) = D._;
  const D._([Object? x]);
  const factory D.named({int x}) = D._named;
  const D._named({Object? x});
}
const d = D();
const e = D.named();
