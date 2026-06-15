# 使用 pgvector 作为向量存储

系统同时需要向量检索（知识条目的 embedding 匹配）和关系型存储（用户、项目、对话记录、审核队列等）。选择 pgvector 扩展 PostgreSQL，使一套数据库同时满足两种需求。

**考虑过的选项**：
- **Milvus**：功能最强但部署复杂（需 etcd + MinIO + Pulsar），与离线私有化部署目标冲突，且对项目级知识库体量来说过重。
- **ChromaDB**：轻量且 Python 原生，但需要额外维护第二个数据库服务。与关系型数据分离意味着跨库查询不可能。
- **pgvector**：一套 PostgreSQL 统一存储，减少离线部署的组件数量，运维简单。

**后果**：Embedding 向量维度需在创建表时确定。大规模（>1M chunks）时检索性能需要通过 IVFFlat/HNSW 索引调优。未来若向量规模增长到需要专用向量数据库，从 pgvector 迁移到 Milvus 需重新 embedding 全量数据。
