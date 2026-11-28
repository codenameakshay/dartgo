extension type E(int it) {
  E.named() : it = 0, assert(this.hashCode == 0);
}
