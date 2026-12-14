# ComputeEndpoint

The address of one of a resource's ports, served through the MKA1 gateway at https://{id}.compute.mka1.com for the first port and https://{id}-{port}.compute.mka1.com for any other (staging adds -staging). A caller authenticates with an MKA1 API key of the owning organization holding read:compute, and the caller's credentials are removed before the request reaches the container. The gateway routes GET, HEAD, POST, PUT, PATCH and DELETE to the workload, and no other method reaches it: it answers a browser's CORS preflight itself, any other OPTIONS request with 405, and a request of any other method with 404. It replaces User-Agent with mka1-workload-gateway. On mka1-runai or runpod, until the gateway has accepted the version Compute records for a port, every method reaches the workload, OPTIONS included, with the caller's User-Agent; from then the six methods, OPTIONS and User-Agent are handled as above, and a request of another method still reaches the workload until every port of the run is served by its own version. At every address the gateway removes the caller's Cookie header and answers TRACE and CONNECT itself with 405. When a running port is first moved to a version, its address can answer 404 to those six methods for an instant, once. Such a port stays bound to the run that served it until the next run of the resource is serving: between two runs its address answers an upstream error, RunPod's own error page on runpod and the gateway's upstream error on mka1-runai. If a run is replaced before its port's first version is accepted, the address answers the same upstream error from when that version is accepted until the next run's version is.


## Fields

| Field              | Type               | Required           | Description        |
| ------------------ | ------------------ | ------------------ | ------------------ |
| `Host`             | `string`           | :heavy_check_mark: | N/A                |
| `Name`             | `string`           | :heavy_check_mark: | N/A                |
| `Port`             | `int64`            | :heavy_check_mark: | N/A                |
| `Protocol`         | `string`           | :heavy_check_mark: | N/A                |
| `URL`              | `*string`          | :heavy_minus_sign: | N/A                |