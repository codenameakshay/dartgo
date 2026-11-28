enum E {
  v1(v2), v2(v1);
  const E(E other);
}
