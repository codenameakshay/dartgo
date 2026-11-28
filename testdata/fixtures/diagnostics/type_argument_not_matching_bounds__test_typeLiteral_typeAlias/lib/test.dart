class C {}
typedef D<T extends int> = C;
var t = D<String>;
