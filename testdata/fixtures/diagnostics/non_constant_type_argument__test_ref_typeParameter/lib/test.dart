import 'dart:ffi';

T genericRef<T extends Struct>(Pointer<T> p) =>
    p.ref;
