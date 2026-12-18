Source: https://pocketbase.io/jsvm/types/core._sVECIRq.html

# Type alias _sVECIRq

```ts
_sVECIRq: Builder
```

contextDBBuilder is a [dbx.Builder] wrapper that associates its given context by default to all builder query operations.

Note that this is intended to be used as a lighter version of dbx.DB.WithContext() as the only thing it copies is the pointer to the existing Builder value and the context is attached lazily with each new user created query.
