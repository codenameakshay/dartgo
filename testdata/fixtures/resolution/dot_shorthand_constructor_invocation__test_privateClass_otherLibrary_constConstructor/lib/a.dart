class _Private {
  const _Private.named();
}

typedef Public = _Private;
const Public p = _Private.named();
