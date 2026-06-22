module.exports = function babelConfig(api) {
  api.cache(true);
  return {
    presets: [require.resolve("expo/node_modules/babel-preset-expo")],
    plugins: [
      ["@babel/plugin-proposal-decorators", { legacy: true }],
      ["@babel/plugin-transform-class-properties", { loose: true }],
      ["@babel/plugin-transform-private-methods", { loose: true }],
      ["@babel/plugin-transform-private-property-in-object", { loose: true }]
    ]
  };
};
