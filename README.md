![Bidire Project Banner](./presentation/banner-main.svg)

# Bidire

**Bidire** is an experimental database project inspired by [Redis](https://github.com/redis), built from the ground up to explore database internals, server architecture, network protocols, storage engines, and data persistence.

The goal is to create a lightweight, standalone database engine with a simple client-server architecture, a custom command protocol, and an extensible storage layer.

Bidire is also a learning-oriented, open-source project focused on understanding how databases work under the hood.

## Commands

Bidire uses a custom command protocol with simple and intuitive commands.

### 1. Set

Stores a key-value pair with a specified TTL (Time To Live).

**Syntax:**
```text
FOKON key value ttl_in_minutes
```

**Example:**
```text
FOKON user:11:name sara 1440
```

### 2. Get

Retrieves the value associated with a key.

**Syntax:**
```text
VIGIR key
```

**Example:**
```text
VIGIR user:11:name
```

### 3. Bulk Set

Stores multiple key-value pairs in a single command.

The number of arguments must be even, with each key followed by its corresponding value.

**Syntax:**
```text
SFOKON key1 value1 key2 value2 ...
```

**Example:**
```text
SFOKON user:11:name sara user:12:name alex
```

### 4. Bulk Get

Retrieves multiple values using their corresponding keys.

**Syntax:**
```text
SVIGIR key1 key2 ...
```

**Example:**
```text
SVIGIR user:11:name user:12:name
```

### 5. Update TTL

Updates the expiration time of an existing key.

**Syntax:**
```text
BOMON key ttl_in_minutes
```

**Example:**
```text
BOMON user:11:name 1200
```

---

*Bidire is an evolving project. Its architecture, command set, and capabilities may change as development progresses.*