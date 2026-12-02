// A tiny reusable "app" library, like the ones teams build on top of k8s-libsonnet.
// See ../../question.md for the exact contract the tests check.
{
  // new(name, image, replicas=1, port=8080):: { deployment: {...}, service: {...} }
  // TODO

  // withEnv(env):: mixin adding env vars (an object {NAME: "value"}) to the first container
  // TODO

  // withResources(cpu, memory):: mixin setting requests.cpu, requests.memory and limits.memory
  // TODO

  // withHPA(min, max, cpu=70):: mixin adding an `hpa` (autoscaling/v2) targeting the deployment
  // TODO
}
