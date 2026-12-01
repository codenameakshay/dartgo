extension E on int {
  v() {}
}

f(){
  E(0).v++;
  ++E(0).v;
}
