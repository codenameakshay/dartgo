T f<T>() => throw 0;

Map<String, int> a = {if (true) f()};
