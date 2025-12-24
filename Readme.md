## Why can a file system not guarantee durability?

**Durability means:**  
`Once I'm told "write succeeded", the data will survive a crash or power loss.`

For this to be true, the data must actually be persisted on disk, not just sitting in RAM or an in-memory cache.

### The core problem with file systems

When an application writes data to a file, it usually goes through the `write()` system call. What actually happens is:

- The data is copied into the **page cache (RAM)**  
- The kernel immediately returns success to the application  
- The **actual disk write happens later**, asynchronously

The operating system does this for performance reasons. Waiting for every disk I/O to complete before returning would make systems unbearably slow.

### What goes wrong

If the system crashes or power is lost **before** the buffered data is flushed to disk:

- The data may be lost entirely  
- Or worse, the file may end up in a partially written or corrupted state  

From the application's point of view, the write already “succeeded”, but in reality the data never made it to stable storage. This is why a typical filesystem write does **not** provide a strong durability guarantee by default.

---

## Different types of databases

### OLTP (Online Transaction Processing)

OLTP systems handle **day-to-day transactions**. They *run the business*.

Key characteristics:
- Many small, fast reads and writes  
- Low latency and high concurrency  
- Strong ACID guarantees  
- Normalized schemas  
- Queries usually touch a small number of rows  

Examples include systems backing payments, orders, user actions, etc.

### OLAP (Online Analytical Processing)

OLAP systems handle **analysis and reporting**. They *understand the business*.

Key characteristics:
- Fewer but heavy read-only queries  
- Queries scan large volumes of data  
- Higher latency is acceptable  
- Denormalized schemas  
- Optimized for reads, often using columnar storage  

These systems are used for aggregates, trends, and long-term insights.

---

## Types of atomicity

Atomicity answers the question: *can someone observe a broken or partial state?*

- **Power-loss atomicity**  
  Can a reader observe a corrupted or half-written state after a crash or power failure?

- **Reader–writer atomicity**  
  Can a reader observe an inconsistent state while a writer is modifying the data concurrently?

---

## Why not use a Hash Table as primary storage?
- **Range Queries and Ordering becomes hectic**
  
  Keys are scattered across buckets based on hash values.
    Full table scans are unavoidable
      
      Range queries are impossible without scanning everything

      Sorting must be done separately which makes it slow and memory heavy

- **Resize would be really tedious**
  
    Hash tables must resize when the load factor increases.
    That means:

      Allocating a bigger table

      Rehashing every key

      Moving all values

    This is:

      O(N) work

      Catastrophic at millions or billions of keys
