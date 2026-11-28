class _Private {
  const _Private.named(int a);
}

typedef Public = _Private;
const Public p = _Private.named(0);
