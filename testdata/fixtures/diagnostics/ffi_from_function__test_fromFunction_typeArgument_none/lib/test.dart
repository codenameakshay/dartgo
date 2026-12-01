import 'dart:ffi';
int f(int x) => x;
void main() {
  Pointer.fromFunction(f);
}
