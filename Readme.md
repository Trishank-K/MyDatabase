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

## Different types of databases

### OLTP (Online Transaction Processing)

OLTP systems handle **day-to-day transactions**. They _run the business_.

Key characteristics:

- Many small, fast reads and writes
- Low latency and high concurrency
- Strong ACID guarantees
- Normalized schemas
- Queries usually touch a small number of rows

Examples include systems backing payments, orders, user actions, etc.

### OLAP (Online Analytical Processing)

OLAP systems handle **analysis and reporting**. They _understand the business_.

Key characteristics:

- Fewer but heavy read-only queries
- Queries scan large volumes of data
- Higher latency is acceptable
- Denormalized schemas
- Optimized for reads, often using columnar storage

These systems are used for aggregates, trends, and long-term insights.

## Types of atomicity

Atomicity answers the question: _can someone observe a broken or partial state?_

- **Power-loss atomicity**  
  Can a reader observe a corrupted or half-written state after a crash or power failure?

- **Reader–writer atomicity**  
  Can a reader observe an inconsistent state while a writer is modifying the data concurrently?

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

      Impractical at millions or billions of keys

## Why not use Sorted Arrays as primary storage?

- **Insertions are O(N)**

  Take a scenario of inserting a key in the array:

      First do a binary search to find the insert position O(log N).

      Then shift the elements by 1 place to accomodate the new key O(N).

- **Similarly, Deletions also take O(N)**

- **Concurrency becomes really hard to achieve**

      One insert would need to shift a contiguous range

      So, That whole range must be locked

      Hence, any concurrent operations requiring something from the effective range would be really slow

## Why use a B-Tree?

- **What is a B-Tree?**

  A B-Tree is a balance n-ary tree similar to a balanced binary tree but here each node stores variable number of keys and branches up to n and n>2. n here is the fan-out(branching factor) of the tree i.e n is equivalent to the max number of key stored in a node + 1.

- **Why use a B-Tree and not a Binary Tree?**

  A disk can only perform a limited number of I/O per second (IOPS). Each level of the tree is a disk read in a lookup, and B-Trees are smaller than binary trees since  
  (log_n(N) < log_2(N)), thus B-Trees use fewer disk reads.

- **Does a bigger value of n prove to be advantageous?**
  It might seem that a larger value of n will lead to fewer levels in a B-Tree which would lead to fewer disk lookups and making the process faster, but it's not the case:
  - **Multiple Page Reads:** Disks and SSDs do not read nodes directly, they read pages and pages store the nodes. So if a node spans in a single page(typically 4kb), it would be great but if a node spans multiple pages, this would lead to multiple page reads and multiple I/Os, thereby losing the advantage.
  - **Expensive writes and splits:** Larger nodes would cause expensive splits since they would require more data to be copied per update. In concurrent systems, this would lead to more lock holding times.

## IO in the unit of pages

- The basic unit of disk I/O is not bytes but sectors which are 512-bytes contiguous blocks on old HDDs. However, this is not a concern fo programs since they interact with OS and not the disk. The OS caches/buffers disk read/writes in the page cache, which consists of 4K-bytes memory block called pages. So there is always a minimal physical I/O size.

- So, even if your program reads 10 bytes:
  - OS loads a 4 KB page
  - Though the program and the user only sees 10 bytes
  - The remaining 3090 KB were still read

- **DBs add another layer and define their own I/O unit:** This unit is often called a DB page or block. The minimum I/O unit implies that tree nodes should be allocated in the multiple of that unit since a half used unit would mean a half wasted I/O. This is another reason against using small n.  


`Hence n should not be too large and not too small. So DBs pick:just enough n to saturate one (or a few) I/O units — and no more`

## B+ Trees
B+Trees are a variant of B-Trees. In a B+Tree, internal nodes do not store values, values only exist in leaf nodes. This leads to shorter nodes, since now the internal nodes have more space for branches.

## Log structured storage

Log structured merge(LSM) trees buffer updates and merge them later to amortize write cost. Data is first written to a small file with recent updates while older data stays in a larger file. When the small file reaches a size limit it is merged into the large file, producing a new sorted file. The merge cost is O(N) but it runs concurrently with reads and writes.

## Multiple levels

Using only two files causes high write amplification because the large file is rewritten often. Adding multiple levels reduces this. Each level is merged into the next larger level when it grows too big. Levels grow exponentially which minimizes write amplification when similarly sized levels are merged. The trade off is that more levels reduce write cost but increase read and query complexity.

## Level - Tree or Array?

A level could be a sorted array and we can find keys using Binary search, but it would still lead to random disk reads. A binary tree is no better since a single page typically would contain a single node and just one key, which wastes a lot of space. So a sensible choice is to use B-tree inside a level which constitutes the "Tree" part in LSM Trees.

## LSM Tree Queries
- Keys can be in any levels, so to query an LSM-tree, the results from each level are combined (n-way merge for range queries).
- For point queries, Bloom filters can be used as an optimization to reduce the number of searched levels, for eg. If Bloom filter says True for a key in a certain level, we search the key in that level, but if it says False, we can skip that level entirely, since `Bloom filters never give false negatives, Only false positives.`