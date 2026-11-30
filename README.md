![bidire project banenr](./presentation/banner-main.svg)

**Bidire** is an experimental database project inspired by [Redis](https://github.com/redis), built from the ground up to explore database internals, server architecture, network protocols, storage engines, and data persistence.

The goal is to create a lightweight, standalone database engine with a simple client-server architecture, a custom command protocol, and an extensible storage layer.

Bidire is also a learning-oriented open-source project focused on understanding how databases work under the hood.

## activities on bidire:

### set


sample:
```
FOKON key value TTL_time_in_minue
```

real:
```
FOKON user_11_name sara 1440 
```


### get


sample:
```
VIGIR key
```

real:
```
VIGIR user_11_name
```

### bulk set


sample:
```
SFOKON key1 value1 key1 value1 ... (mod 2)
```

real:
```
SFOKON user:11:name sara user:12:name alex
```




### bulk get

sample:
```
SVIGIR key1 key2 ...
```

real:
```
SVIGIR user_11_name user:12:name
```




### update ttl

sample:
```
BOMON key1 TTL_time_in_minue
```


real:
```
BOMON user_11_name 1200
```






